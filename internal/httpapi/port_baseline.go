package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"localops/internal/auth"
	"localops/internal/store"
)

func registerPortBaselineRoutes(mux *http.ServeMux, listen string, manager *auth.Manager, sources Sources) {
	mux.HandleFunc("/api/v1/ports/baseline", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		cookie, err := r.Cookie("localops_session")
		if err != nil {
			writeError(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		csrf, ok := manager.Session(cookie.Value)
		if !ok {
			writeError(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.RawQuery != "" {
			writeError(w, "query not allowed", http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodGet {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			view, err := sources.PortBaselineRead(ctx)
			if err != nil {
				writeError(w, "port baseline unavailable", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(view)
			return
		}
		if r.Header.Get("Origin") != "http://"+listen || subtle.ConstantTimeCompare([]byte(csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
			writeError(w, "forbidden", http.StatusForbidden)
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
		decoder.DisallowUnknownFields()
		var request struct {
			Confirmation string `json:"confirmation"`
		}
		if err := decoder.Decode(&request); err != nil {
			writeError(w, "invalid request", http.StatusBadRequest)
			return
		}
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF || request.Confirmation != "SAVE PORT BASELINE" {
			writeError(w, "invalid confirmation", http.StatusBadRequest)
			return
		}
		if sources.PortBaselineSave == nil || sources.Audit == nil {
			writeError(w, "port baseline unavailable", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "ports", Outcome: "requested"}); err != nil {
			writeError(w, "audit unavailable", http.StatusServiceUnavailable)
			return
		}
		view, err := sources.PortBaselineSave(ctx)
		outcome := "saved"
		if err != nil {
			outcome = "failed"
		}
		auditCtx, auditCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer auditCancel()
		if auditErr := sources.Audit(auditCtx, store.Event{At: time.Now().UTC(), Type: "config_change", Module: "ports", Outcome: outcome}); auditErr != nil || err != nil {
			writeError(w, "port baseline unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(view)
	})
}
