package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"localops/internal/auth"
	"localops/internal/config"
	"localops/internal/docker"
	"localops/internal/management"
	"localops/internal/network"
	"localops/internal/observability"
	"localops/internal/ports"
	"localops/internal/processes"
	"localops/internal/services"
	"localops/internal/storage"
	"localops/internal/store"
	"localops/internal/system"
	"localops/web"
)

type SystemCollector interface {
	Snapshot(context.Context) (system.Snapshot, error)
}

type PortCollector func(context.Context) ([]ports.Socket, error)
type ProcessCollector func(context.Context) ([]processes.Process, error)
type StorageCollector func(context.Context) ([]storage.Mount, error)
type PartitionCollector func(context.Context) ([]storage.Partition, error)
type HomeScanCollector func(context.Context) (storage.ScanResult, error)
type NetworkCollector func(context.Context) ([]network.Interface, error)
type HistoryReader func(context.Context, time.Time, int) ([]store.MetricSample, error)
type NetworkHistoryReader func(context.Context, string, time.Time, int) ([]store.NetworkSample, error)
type TimelineReader func(context.Context, time.Time, int) ([]store.Event, error)
type ActivityReader func(context.Context, string, int) ([]store.Event, error)
type AlertReader func(context.Context) (observability.AlertView, error)
type AlertRulesWriter func(context.Context, observability.AlertRules) (observability.AlertView, error)
type AlertAcknowledger func(context.Context, string, string) (observability.AlertView, error)
type PortBaselineReader func(context.Context) (observability.PortBaselineView, error)
type PortBaselineWriter func(context.Context) (observability.PortBaselineView, error)
type ServiceCollector func(context.Context) services.Snapshot
type ServiceLogsCollector func(context.Context, string, string) (services.ServiceLogs, error)
type DockerCollector func(context.Context) docker.Snapshot
type DockerStatsCollector func(context.Context, string) (docker.Stats, error)
type DockerDetailsCollector func(context.Context, string) (docker.Details, error)
type DockerLogsCollector func(context.Context, string) (docker.Logs, error)
type DockerStorageCollector func(context.Context) (docker.DiskUsage, error)
type AuditWriter func(context.Context, store.Event) error
type SettingsReader func(context.Context) (config.SettingsView, error)
type SettingsWriter func(context.Context, config.Preferences) (config.SettingsView, error)
type ProcessTerminator func(context.Context, management.ProcessRequest) error
type DockerAction func(context.Context, management.DockerRequest) error
type ServiceAction func(context.Context, management.ServiceRequest) error

type Sources struct {
	System               SystemCollector
	SystemStreamInterval time.Duration
	StreamShutdown       <-chan struct{}
	Ports                PortCollector
	Processes            ProcessCollector
	Storage              StorageCollector
	Partitions           PartitionCollector
	HomeScan             HomeScanCollector
	Network              NetworkCollector
	History              HistoryReader
	NetworkHistory       NetworkHistoryReader
	Activity             ActivityReader
	Timeline             TimelineReader
	AlertRead            AlertReader
	AlertRulesSave       AlertRulesWriter
	AlertAcknowledge     AlertAcknowledger
	PortBaselineRead     PortBaselineReader
	PortBaselineSave     PortBaselineWriter
	Services             ServiceCollector
	ServiceLogs          ServiceLogsCollector
	Docker               DockerCollector
	DockerStats          DockerStatsCollector
	DockerDetails        DockerDetailsCollector
	DockerLogs           DockerLogsCollector
	DockerStorage        DockerStorageCollector
	Audit                AuditWriter
	SettingsRead         SettingsReader
	SettingsWrite        SettingsWriter
	TerminateProcess     ProcessTerminator
	DockerAction         DockerAction
	ServiceAction        ServiceAction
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
	readErrors := newReadErrorReporter(sources.Audit, time.Now)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, "not found", http.StatusNotFound)
	})
	mux.Handle("/", web.Handler())
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	})
	if manager != nil {
		if sources.Timeline != nil {
			registerTimelineRoute(mux, manager, sources.Timeline)
		}
		if sources.AlertRead != nil {
			registerAlertRoutes(mux, listen, manager, sources)
		}
		if sources.PortBaselineRead != nil {
			registerPortBaselineRoutes(mux, listen, manager, sources)
		}
		if sources.HomeScan != nil {
			busy := make(chan struct{}, 1)
			mux.HandleFunc("/api/v1/storage/home-scan", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				select {
				case busy <- struct{}{}:
					defer func() { <-busy }()
				default:
					writeError(w, "scan already running", http.StatusTooManyRequests)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				result, err := sources.HomeScan(ctx)
				if err != nil {
					readErrors.Record(r.Context(), "storage")
					writeError(w, "home scan unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(result)
			})
		}
		if sources.NetworkHistory != nil {
			mux.HandleFunc("/api/v1/network/history", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				query, err := url.ParseQuery(r.URL.RawQuery)
				if err != nil {
					writeError(w, "invalid query", http.StatusBadRequest)
					return
				}
				for key, values := range query {
					if (key != "name" && key != "since" && key != "limit") || len(values) != 1 {
						writeError(w, "invalid query", http.StatusBadRequest)
						return
					}
				}
				name := query.Get("name")
				if !store.ValidNetworkName(name) {
					writeError(w, "invalid interface", http.StatusBadRequest)
					return
				}
				since := time.Now().Add(-7 * 24 * time.Hour)
				if value := query.Get("since"); value != "" {
					since, err = time.Parse(time.RFC3339, value)
					if err != nil {
						writeError(w, "invalid since", http.StatusBadRequest)
						return
					}
				}
				limit := 1000
				if value := query.Get("limit"); value != "" {
					limit, err = strconv.Atoi(value)
					if err != nil || limit < 1 || limit > 10000 {
						writeError(w, "invalid limit", http.StatusBadRequest)
						return
					}
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				items, err := sources.NetworkHistory(ctx, name, since, limit)
				if err != nil {
					readErrors.Record(r.Context(), "network")
					writeError(w, "network history unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(items)
			})
		}
		if sources.ServiceLogs != nil {
			mux.HandleFunc("/api/v1/services/logs", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				query, err := url.ParseQuery(r.URL.RawQuery)
				if err != nil {
					writeError(w, "invalid query", http.StatusBadRequest)
					return
				}
				scope, name := query.Get("scope"), query.Get("name")
				if len(query) != 2 || len(query["scope"]) != 1 || len(query["name"]) != 1 || !services.ValidJournalTarget(scope, name) {
					writeError(w, "invalid service target", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()
				logs, err := sources.ServiceLogs(ctx, scope, name)
				if err != nil {
					readErrors.Record(r.Context(), "services")
					writeError(w, "service logs unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				_ = json.NewEncoder(w).Encode(logs)
			})
		}
		if sources.DockerStorage != nil {
			mux.HandleFunc("/api/v1/docker/storage", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "invalid query", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
				defer cancel()
				usage, err := sources.DockerStorage(ctx)
				if err != nil {
					readErrors.Record(r.Context(), "docker")
					writeError(w, "Docker storage unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(usage)
			})
		}
		if sources.DockerDetails != nil {
			mux.HandleFunc("/api/v1/docker/details", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				query, err := url.ParseQuery(r.URL.RawQuery)
				if err != nil {
					writeError(w, "invalid query", http.StatusBadRequest)
					return
				}
				id := query.Get("id")
				if len(query) != 1 || len(query["id"]) != 1 || !management.ValidDockerID(id) {
					writeError(w, "invalid Docker ID", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()
				details, err := sources.DockerDetails(ctx, id)
				if err != nil {
					readErrors.Record(r.Context(), "docker")
					writeError(w, "Docker details unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				_ = json.NewEncoder(w).Encode(details)
			})
		}
		if sources.DockerLogs != nil {
			mux.HandleFunc("/api/v1/docker/logs", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				query, err := url.ParseQuery(r.URL.RawQuery)
				if err != nil {
					writeError(w, "invalid query", http.StatusBadRequest)
					return
				}
				id := query.Get("id")
				if len(query) != 1 || len(query["id"]) != 1 || !management.ValidDockerID(id) {
					writeError(w, "invalid Docker ID", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()
				logs, err := sources.DockerLogs(ctx, id)
				if err != nil {
					readErrors.Record(r.Context(), "docker")
					writeError(w, "Docker logs unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				_ = json.NewEncoder(w).Encode(logs)
			})
		}
		if sources.DockerStats != nil {
			mux.HandleFunc("/api/v1/docker/stats", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				query, err := url.ParseQuery(r.URL.RawQuery)
				if err != nil {
					writeError(w, "invalid query", http.StatusBadRequest)
					return
				}
				id := query.Get("id")
				if len(query) != 1 || len(query["id"]) != 1 || !management.ValidDockerID(id) {
					writeError(w, "invalid Docker ID", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()
				stats, err := sources.DockerStats(ctx, id)
				if err != nil {
					readErrors.Record(r.Context(), "docker")
					writeError(w, "Docker stats unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(stats)
			})
		}
		if sources.ServiceAction != nil {
			mux.HandleFunc("/api/v1/services/action", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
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
				if r.Header.Get("Origin") != "http://"+listen || subtle.ConstantTimeCompare([]byte(csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
					writeError(w, "forbidden", http.StatusForbidden)
					return
				}
				decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
				decoder.DisallowUnknownFields()
				var request management.ServiceRequest
				if err := decoder.Decode(&request); err != nil {
					writeError(w, "invalid request", http.StatusBadRequest)
					return
				}
				var extra any
				if err := decoder.Decode(&extra); err != io.EOF || !management.ValidServiceRequest(request) {
					writeError(w, "invalid service action", http.StatusBadRequest)
					return
				}
				if sources.Audit == nil {
					writeError(w, "audit unavailable", http.StatusServiceUnavailable)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
				defer cancel()
				target := request.Scope + ":" + request.Name
				if err := sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "action_request", Module: "services", Outcome: request.Operation, Target: target}); err != nil {
					writeError(w, "audit unavailable", http.StatusServiceUnavailable)
					return
				}
				if err := sources.ServiceAction(ctx, request); err != nil {
					if auditErr := auditActionOutcome(sources.Audit, store.Event{At: time.Now().UTC(), Type: "action_outcome", Module: "services", Outcome: "denied", Target: target}); auditErr != nil {
						slog.Error("service action audit failed", "error", auditErr)
					}
					writeError(w, "service action denied", http.StatusForbidden)
					return
				}
				if err := auditActionOutcome(sources.Audit, store.Event{At: time.Now().UTC(), Type: "action_outcome", Module: "services", Outcome: "ok", Target: target}); err != nil {
					slog.Error("service action audit failed", "error", err)
				}
				w.WriteHeader(http.StatusNoContent)
			})
		}
		if sources.DockerAction != nil {
			mux.HandleFunc("/api/v1/docker/action", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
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
				if r.Header.Get("Origin") != "http://"+listen || subtle.ConstantTimeCompare([]byte(csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
					writeError(w, "forbidden", http.StatusForbidden)
					return
				}
				decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
				decoder.DisallowUnknownFields()
				var request management.DockerRequest
				if err := decoder.Decode(&request); err != nil {
					writeError(w, "invalid request", http.StatusBadRequest)
					return
				}
				var extra any
				if err := decoder.Decode(&extra); err != io.EOF || !management.ValidDockerRequest(request) {
					writeError(w, "invalid Docker action", http.StatusBadRequest)
					return
				}
				if sources.Audit == nil {
					writeError(w, "audit unavailable", http.StatusServiceUnavailable)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
				defer cancel()
				if err := sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "action_request", Module: "docker", Outcome: request.Operation, Target: request.ID}); err != nil {
					writeError(w, "audit unavailable", http.StatusServiceUnavailable)
					return
				}
				if err := sources.DockerAction(ctx, request); err != nil {
					if auditErr := auditActionOutcome(sources.Audit, store.Event{At: time.Now().UTC(), Type: "action_outcome", Module: "docker", Outcome: "denied", Target: request.ID}); auditErr != nil {
						slog.Error("Docker action audit failed", "error", auditErr)
					}
					writeError(w, "Docker action denied", http.StatusForbidden)
					return
				}
				if err := auditActionOutcome(sources.Audit, store.Event{At: time.Now().UTC(), Type: "action_outcome", Module: "docker", Outcome: "ok", Target: request.ID}); err != nil {
					slog.Error("Docker action audit failed", "error", err)
				}
				w.WriteHeader(http.StatusNoContent)
			})
		}
		if sources.TerminateProcess != nil {
			mux.HandleFunc("/api/v1/processes/terminate", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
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
				if r.Header.Get("Origin") != "http://"+listen || subtle.ConstantTimeCompare([]byte(csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
					writeError(w, "forbidden", http.StatusForbidden)
					return
				}
				decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
				decoder.DisallowUnknownFields()
				var request management.ProcessRequest
				if err := decoder.Decode(&request); err != nil {
					writeError(w, "invalid request", http.StatusBadRequest)
					return
				}
				var extra any
				if err := decoder.Decode(&extra); err != io.EOF {
					writeError(w, "invalid request", http.StatusBadRequest)
					return
				}
				if request.PID <= 2 || request.ExpectedStartTicks == 0 || request.ExpectedName == "" || len(request.ExpectedName) > 128 || request.Confirmation != "TERMINATE "+strconv.Itoa(request.PID) {
					writeError(w, "invalid confirmation or target", http.StatusBadRequest)
					return
				}
				if sources.Audit == nil {
					writeError(w, "audit unavailable", http.StatusServiceUnavailable)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				defer cancel()
				target := strconv.Itoa(request.PID)
				if err := sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "action_request", Module: "processes", Outcome: "requested", Target: target}); err != nil {
					writeError(w, "audit unavailable", http.StatusServiceUnavailable)
					return
				}
				if err := sources.TerminateProcess(ctx, request); err != nil {
					if auditErr := auditActionOutcome(sources.Audit, store.Event{At: time.Now().UTC(), Type: "action_outcome", Module: "processes", Outcome: "denied", Target: target}); auditErr != nil {
						slog.Error("process action audit failed", "error", auditErr)
					}
					writeError(w, "process termination denied", http.StatusForbidden)
					return
				}
				if err := auditActionOutcome(sources.Audit, store.Event{At: time.Now().UTC(), Type: "action_outcome", Module: "processes", Outcome: "ok", Target: target}); err != nil {
					slog.Error("process action audit failed", "error", err)
				}
				w.WriteHeader(http.StatusNoContent)
			})
		}
		if sources.SettingsRead != nil {
			mux.HandleFunc("/api/v1/settings", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet && r.Method != http.MethodPut {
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
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				var view config.SettingsView
				if r.Method == http.MethodPut {
					if r.Header.Get("Origin") != "http://"+listen || subtle.ConstantTimeCompare([]byte(csrf), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
						writeError(w, "forbidden", http.StatusForbidden)
						return
					}
					if sources.SettingsWrite == nil {
						writeError(w, "settings read-only", http.StatusServiceUnavailable)
						return
					}
					decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
					decoder.DisallowUnknownFields()
					var input config.Preferences
					if err := decoder.Decode(&input); err != nil {
						writeError(w, "invalid request", http.StatusBadRequest)
						return
					}
					var extra any
					if err := decoder.Decode(&extra); err != io.EOF {
						writeError(w, "invalid request", http.StatusBadRequest)
						return
					}
					if err := config.ValidatePreferences(input); err != nil {
						writeError(w, "invalid settings", http.StatusBadRequest)
						return
					}
					view, err = sources.SettingsWrite(ctx, input)
				} else {
					view, err = sources.SettingsRead(ctx)
				}
				if err != nil {
					if r.Method == http.MethodGet {
						readErrors.Record(r.Context(), "settings")
					}
					writeError(w, "settings unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(view)
			})
		}
		if sources.Docker != nil {
			mux.HandleFunc("/api/v1/docker", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(sources.Docker(ctx))
			})
		}
		if sources.Services != nil {
			mux.HandleFunc("/api/v1/services", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(sources.Services(ctx))
			})
		}
		if sources.History != nil {
			mux.HandleFunc("/api/v1/history", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				query, err := url.ParseQuery(r.URL.RawQuery)
				if err != nil {
					writeError(w, "invalid query", http.StatusBadRequest)
					return
				}
				for key, values := range query {
					if (key != "since" && key != "limit") || len(values) != 1 {
						writeError(w, "invalid query", http.StatusBadRequest)
						return
					}
				}
				since := time.Now().Add(-7 * 24 * time.Hour)
				if value := query.Get("since"); value != "" {
					since, err = time.Parse(time.RFC3339, value)
					if err != nil {
						writeError(w, "invalid since", http.StatusBadRequest)
						return
					}
				}
				limit := 1000
				if value := query.Get("limit"); value != "" {
					limit, err = strconv.Atoi(value)
					if err != nil || limit < 1 || limit > 10000 {
						writeError(w, "invalid limit", http.StatusBadRequest)
						return
					}
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				items, err := sources.History(ctx, since, limit)
				if err != nil {
					readErrors.Record(r.Context(), "history")
					writeError(w, "history unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(items)
			})
		}
		if sources.Activity != nil {
			mux.HandleFunc("/api/v1/activity", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				query, err := url.ParseQuery(r.URL.RawQuery)
				if err != nil {
					writeError(w, "invalid query", http.StatusBadRequest)
					return
				}
				for key, values := range query {
					if (key != "module" && key != "limit") || len(values) != 1 {
						writeError(w, "invalid query", http.StatusBadRequest)
						return
					}
				}
				module := query.Get("module")
				if len(module) > 64 || strings.ContainsAny(module, "\r\n\x00") {
					writeError(w, "invalid module", http.StatusBadRequest)
					return
				}
				limit := 100
				if value := query.Get("limit"); value != "" {
					limit, err = strconv.Atoi(value)
					if err != nil || limit < 1 || limit > 1000 {
						writeError(w, "invalid limit", http.StatusBadRequest)
						return
					}
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				items, err := sources.Activity(ctx, module, limit)
				if err != nil {
					readErrors.Record(r.Context(), "activity")
					writeError(w, "activity unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(items)
			})
		}
		if sources.Network != nil {
			mux.HandleFunc("/api/v1/network", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				items, err := sources.Network(ctx)
				if err != nil {
					readErrors.Record(r.Context(), "network")
					writeError(w, "network unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(items)
			})
		}
		if sources.Partitions != nil {
			mux.HandleFunc("/api/v1/storage/partitions", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				items, err := sources.Partitions(ctx)
				if err != nil {
					readErrors.Record(r.Context(), "storage")
					writeError(w, "partitions unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(items)
			})
		}
		if sources.Storage != nil {
			mux.HandleFunc("/api/v1/storage", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				mounts, err := sources.Storage(ctx)
				if err != nil {
					readErrors.Record(r.Context(), "storage")
					writeError(w, "storage unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(mounts)
			})
		}
		if sources.Processes != nil {
			mux.HandleFunc("/api/v1/processes", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				items, err := sources.Processes(ctx)
				if err != nil {
					readErrors.Record(r.Context(), "processes")
					writeError(w, "processes unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(items)
			})
		}
		if sources.Ports != nil {
			mux.HandleFunc("/api/v1/ports", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				sockets, err := sources.Ports(ctx)
				if err != nil {
					readErrors.Record(r.Context(), "ports")
					writeError(w, "ports unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(sockets)
			})
		}
		if sources.System != nil {
			streamSlots := make(chan struct{}, 4)
			stream := newSystemStreamHub(sources.System, sources.SystemStreamInterval, sources.StreamShutdown, readErrors)
			mux.HandleFunc("/api/v1/system/events", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				flusher, ok := w.(http.Flusher)
				if !ok {
					writeError(w, "stream unavailable", http.StatusServiceUnavailable)
					return
				}
				select {
				case streamSlots <- struct{}{}:
					defer func() { <-streamSlots }()
				default:
					writeError(w, "too many streams", http.StatusTooManyRequests)
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("X-Accel-Buffering", "no")
				updates := stream.subscribe()
				defer stream.unsubscribe(updates)
				for {
					select {
					case <-r.Context().Done():
						return
					case <-sources.StreamShutdown:
						return
					case frame := <-updates:
						if _, ok := manager.Session(cookie.Value); !ok || r.Context().Err() != nil {
							return
						}
						if _, err := w.Write(frame); err != nil {
							return
						}
						flusher.Flush()
					}
				}
			})
			mux.HandleFunc("/api/v1/system", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					writeError(w, "method not allowed", http.StatusMethodNotAllowed)
					return
				}
				cookie, err := r.Cookie("localops_session")
				if err != nil {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if _, ok := manager.Session(cookie.Value); !ok {
					writeError(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				if r.URL.RawQuery != "" {
					writeError(w, "query not allowed", http.StatusBadRequest)
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				snapshot, err := sources.System.Snapshot(ctx)
				if err != nil {
					readErrors.Record(r.Context(), "system")
					writeError(w, "system metrics unavailable", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(snapshot)
			})
		}
		mux.HandleFunc("/api/v1/login", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				writeError(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if r.Header.Get("Origin") != "http://"+listen {
				writeError(w, "forbidden", http.StatusForbidden)
				return
			}
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
			decoder.DisallowUnknownFields()
			var input struct {
				Password string `json:"password"`
			}
			if err := decoder.Decode(&input); err != nil {
				writeError(w, "invalid request", http.StatusBadRequest)
				return
			}
			var extra any
			if err := decoder.Decode(&extra); err != io.EOF {
				writeError(w, "invalid request", http.StatusBadRequest)
				return
			}
			token, csrf, ok := manager.Login(input.Password)
			if !ok {
				writeError(w, "unauthorized", http.StatusUnauthorized)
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
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(struct {
				CSRF string `json:"csrf"`
			}{csrf})
		})
		mux.HandleFunc("/api/v1/logout", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				writeError(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if r.Header.Get("Origin") != "http://"+listen {
				writeError(w, "forbidden", http.StatusForbidden)
				return
			}
			cookie, err := r.Cookie("localops_session")
			if err != nil {
				writeError(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			if !manager.Logout(cookie.Value, r.Header.Get("X-CSRF-Token")) {
				writeError(w, "forbidden", http.StatusForbidden)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "localops_session", Path: "/api/v1", MaxAge: -1, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
			w.WriteHeader(http.StatusNoContent)
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status := &statusWriter{ResponseWriter: w}
		w = status
		defer func() {
			if sources.Audit == nil || !strings.HasPrefix(r.URL.Path, "/api/v1/") || (status.code != http.StatusUnauthorized && status.code != http.StatusForbidden) {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if err := sources.Audit(ctx, store.Event{At: time.Now().UTC(), Type: "authorization_failure", Module: "auth", Outcome: "denied"}); err != nil {
				slog.Error("authorization audit failed", "error", err)
			}
		}()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		} else {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		}
		if r.Host != listen || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+listen) {
			writeError(w, "forbidden", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func writeError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	type detail struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	_ = json.NewEncoder(w).Encode(struct {
		Error detail `json:"error"`
	}{Error: detail{Code: strings.ToLower(strings.ReplaceAll(http.StatusText(status), " ", "_")), Message: message}})
}

// Once a management operation has run, a disconnected client must not prevent
// its outcome from being recorded. The writer still has a strict time limit.
func auditActionOutcome(write AuditWriter, event store.Event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return write(ctx, event)
}

func (w *statusWriter) WriteHeader(code int) {
	if w.code != 0 {
		return
	}
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(data []byte) (int, error) {
	if w.code == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *statusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}
