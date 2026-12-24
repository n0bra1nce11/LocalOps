package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"localops/internal/auth"
	"localops/internal/network"
	"localops/internal/ports"
	"localops/internal/processes"
	"localops/internal/storage"
	"localops/internal/system"
	"localops/web"
)

type SystemCollector interface {
	Snapshot(context.Context) (system.Snapshot, error)
}

type PortCollector func(context.Context) ([]ports.Socket, error)
type ProcessCollector func(context.Context) ([]processes.Process, error)
type StorageCollector func(context.Context) ([]storage.Mount, error)
type NetworkCollector func(context.Context) ([]network.Interface, error)

type Sources struct {
	System    SystemCollector
	Ports     PortCollector
	Processes ProcessCollector
	Storage   StorageCollector
	Network   NetworkCollector
}

// New exposes only non-sensitive endpoints until session authentication is ready.
func New(listen string) http.Handler {
	return newHandler(listen, nil, Sources{})
}

func NewWithAuth(listen string, manager *auth.Manager, sources Sources) http.Handler {
	return newHandler(listen, manager, sources)
}

func newHandler(listen string, manager *auth.Manager, sources Sources) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/", web.Handler())
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	})
	if manager != nil {
		if sources.Network != nil {
			mux.HandleFunc("/api/v1/network", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				items, err := sources.Network(ctx)
				if err != nil {
					http.Error(w, "network unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(items)
			})
		}
		if sources.Storage != nil {
			mux.HandleFunc("/api/v1/storage", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				mounts, err := sources.Storage(ctx)
				if err != nil {
					http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(mounts)
			})
		}
		if sources.Processes != nil {
			mux.HandleFunc("/api/v1/processes", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				items, err := sources.Processes(ctx)
				if err != nil {
					http.Error(w, "processes unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(items)
			})
		}
		if sources.Ports != nil {
			mux.HandleFunc("/api/v1/ports", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				sockets, err := sources.Ports(ctx)
				if err != nil {
					http.Error(w, "ports unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(sockets)
			})
		}
		if sources.System != nil {
			mux.HandleFunc("/api/v1/system", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				snapshot, err := sources.System.Snapshot(ctx)
				if err != nil {
					http.Error(w, "system metrics unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(snapshot)
			})
		}
		mux.HandleFunc("/api/v1/login", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if r.Header.Get("Origin") != "http://"+listen {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			decoder := json.NewDecoder(io.LimitReader(r.Body, 2049))
			decoder.DisallowUnknownFields()
			var input struct {
				Password string `json:"password"`
			}
			if err := decoder.Decode(&input); err != nil {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			var extra any
			if err := decoder.Decode(&extra); err != io.EOF {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			token, csrf, ok := manager.Login(input.Password)
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "localops_session", Value: token, Path: "/api/v1", MaxAge: 8 * 60 * 60, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(struct {
				CSRF string `json:"csrf"`
			}{csrf})
		})
		mux.HandleFunc("/api/v1/session", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			cookie, err := r.Cookie("localops_session")
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			csrf, ok := manager.Session(cookie.Value)
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(struct {
				CSRF string `json:"csrf"`
			}{csrf})
		})
		mux.HandleFunc("/api/v1/logout", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if r.Header.Get("Origin") != "http://"+listen {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			cookie, err := r.Cookie("localops_session")
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			if !manager.Logout(cookie.Value, r.Header.Get("X-CSRF-Token")) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "localops_session", Path: "/api/v1", MaxAge: -1, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
			w.WriteHeader(http.StatusNoContent)
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		} else {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		}
		if r.Host != listen || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+listen) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
