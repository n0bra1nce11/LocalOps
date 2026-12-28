package httpapi

import (
	"context"
	"encoding/json"
	"localops/internal/auth"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func registerTimelineRoute(mux *http.ServeMux, manager *auth.Manager, read TimelineReader) {
	mux.HandleFunc("/api/v1/timeline", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, "method not allowed", 405)
			return
		}
		cookie, err := r.Cookie("localops_session")
		if err != nil {
			writeError(w, "unauthorized", 401)
			return
		}
		if _, ok := manager.Session(cookie.Value); !ok {
			writeError(w, "unauthorized", 401)
			return
		}
		query, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			writeError(w, "invalid query", http.StatusBadRequest)
			return
		}
		for key, values := range query {
			if (key != "limit" && key != "hours") || len(values) != 1 {
				writeError(w, "invalid query", 400)
				return
			}
		}
		limit := 100
		hours := 24
		if raw := query.Get("limit"); raw != "" {
			limit, err = strconv.Atoi(raw)
			if err != nil || limit < 1 || limit > 500 {
				writeError(w, "invalid limit", 400)
				return
			}
		}
		if raw := query.Get("hours"); raw != "" {
			hours, err = strconv.Atoi(raw)
			if err != nil || hours < 1 || hours > 168 {
				writeError(w, "invalid hours", 400)
				return
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		events, err := read(ctx, time.Now().UTC().Add(-time.Duration(hours)*time.Hour), limit)
		if err != nil {
			writeError(w, "timeline unavailable", 503)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(events)
	})
}
