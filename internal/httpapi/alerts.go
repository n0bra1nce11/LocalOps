package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"localops/internal/auth"
	"localops/internal/observability"
	"localops/internal/store"
)

func registerAlertRoutes(mux *http.ServeMux, listen string, manager *auth.Manager, sources Sources) {
	authCheck := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		cookie, err := r.Cookie("localops_session")
		if err != nil {
			writeError(w, "unauthorized", 401)
			return "", false
		}
		csrf, ok := manager.Session(cookie.Value)
		if !ok {
			writeError(w, "unauthorized", 401)
			return "", false
		}
		if r.URL.RawQuery != "" {
			writeError(w, "query not allowed", 400)
			return "", false
		}
		return csrf, true
	}
	writeCheck := func(w http.ResponseWriter, r *http.Request, csrf string) bool {
		if r.Header.Get("Origin") != "http://"+listen || subtle.ConstantTimeCompare([]byte(csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
			writeError(w, "forbidden", 403)
			return false
		}
		return true
	}
	mux.HandleFunc("/api/v1/alerts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			writeError(w, "method not allowed", 405)
			return
		}
		if _, ok := authCheck(w, r); !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		view, err := sources.AlertRead(ctx)
		if err != nil {
			writeError(w, "alerts unavailable", 503)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(view)
	})
	mux.HandleFunc("/api/v1/alerts/rules", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			writeError(w, "method not allowed", 405)
			return
		}
		csrf, ok := authCheck(w, r)
		if !ok || !writeCheck(w, r, csrf) {
			return
		}
		var req struct {
			DiskHigh           *bool `json:"disk_high"`
			ServiceFailed      *bool `json:"service_failed"`
			ContainerUnhealthy *bool `json:"container_unhealthy"`
			Desktop            *bool `json:"desktop"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
		dec.DisallowUnknownFields()
		if dec.Decode(&req) != nil {
			writeError(w, "invalid request", 400)
			return
		}
		var extra any
		if dec.Decode(&extra) != io.EOF || req.DiskHigh == nil || req.ServiceFailed == nil || req.ContainerUnhealthy == nil || req.Desktop == nil {
			writeError(w, "invalid request", 400)
			return
		}
		if sources.AlertRulesSave == nil || sources.Audit == nil {
			writeError(w, "alerts unavailable", 503)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "alerts", Outcome: "requested"}); err != nil {
			writeError(w, "audit unavailable", 503)
			return
		}
		view, err := sources.AlertRulesSave(ctx, observability.AlertRules{DiskHigh: *req.DiskHigh, ServiceFailed: *req.ServiceFailed, ContainerUnhealthy: *req.ContainerUnhealthy, Desktop: *req.Desktop})
		outcome := "saved"
		if err != nil {
			outcome = "failed"
		}
		auditCtx, auditCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer auditCancel()
		auditErr := sources.Audit(auditCtx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "alerts", Outcome: outcome})
		if err != nil || auditErr != nil {
			writeError(w, "alerts unavailable", 503)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(view)
	})
	mux.HandleFunc("/api/v1/alerts/acknowledge", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeError(w, "method not allowed", 405)
			return
		}
		csrf, ok := authCheck(w, r)
		if !ok || !writeCheck(w, r, csrf) {
			return
		}
		var req struct {
			Rule   string `json:"rule"`
			Target string `json:"target"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512))
		dec.DisallowUnknownFields()
		if dec.Decode(&req) != nil {
			writeError(w, "invalid request", 400)
			return
		}
		var extra any
		if dec.Decode(&extra) != io.EOF || req.Rule == "" || req.Target == "" || len(req.Target) > 256 {
			writeError(w, "invalid request", 400)
			return
		}
		if sources.AlertAcknowledge == nil || sources.Audit == nil {
			writeError(w, "alerts unavailable", 503)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "alerts", Outcome: "acknowledge_requested"}); err != nil {
			writeError(w, "audit unavailable", http.StatusServiceUnavailable)
			return
		}
		view, err := sources.AlertAcknowledge(ctx, req.Rule, req.Target)
		if err != nil {
			_ = sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "alerts", Outcome: "acknowledge_failed"})
			writeError(w, "alert not active", 400)
			return
		}
		if err := sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "alerts", Outcome: "acknowledged"}); err != nil {
			writeError(w, "audit unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(view)
	})
}
