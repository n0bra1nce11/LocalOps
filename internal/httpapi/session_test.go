package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"localops/internal/auth"
	"localops/internal/config"
	"localops/internal/docker"
	"localops/internal/management"
	"localops/internal/network"
	"localops/internal/ports"
	"localops/internal/processes"
	"localops/internal/services"
	"localops/internal/storage"
	"localops/internal/store"
	"localops/internal/system"
)

func TestDockerRouteRequiresSessionAndReturnsUnavailable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Docker: func(context.Context) docker.Snapshot {
		return docker.Snapshot{Status: "permission_denied", Containers: []docker.Container{}, NetworksStatus: "unavailable", Networks: []docker.Network{}, VolumesStatus: "unavailable", Volumes: []docker.Volume{}}
	}})
	if got := request(h, "GET", "/api/v1/docker", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	w := request(h, "GET", "/api/v1/docker", "", "", login.Result().Cookies(), "")
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"status":"permission_denied"`)) {
		t.Fatalf("docker = %d: %s", w.Code, w.Body.String())
	}
}

func TestHomeScanRequiresSessionAndRejectsParameters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{HomeScan: func(context.Context) (storage.ScanResult, error) {
		calls++
		return storage.ScanResult{Items: []storage.ScanItem{{Name: "project", Bytes: 5, Files: 1}}, Entries: 1, Complete: true}, nil
	}})
	if got := request(h, "GET", "/api/v1/storage/home-scan", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthorized = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	if got := request(h, "GET", "/api/v1/storage/home-scan?path=/etc", "", "", cookies, "").Code; got != 400 {
		t.Fatalf("query = %d", got)
	}
	if got := request(h, "POST", "/api/v1/storage/home-scan", "http://127.0.0.1:9876", "", cookies, "").Code; got != 405 {
		t.Fatalf("method = %d", got)
	}
	w := request(h, "GET", "/api/v1/storage/home-scan", "", "", cookies, "")
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"name":"project"`)) || calls != 1 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("scan = %d %s calls=%d", w.Code, w.Body.String(), calls)
	}
}

func TestAuthenticationFailuresAreAuditedWithoutSecrets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var events []store.Event
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{System: system.New("/missing", "/missing"), Audit: func(_ context.Context, event store.Event) error { events = append(events, event); return nil }})
	bad := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"top secret password"}`, nil, "")
	if bad.Code != 401 {
		t.Fatalf("login = %d", bad.Code)
	}
	unauthorized := request(h, "GET", "/api/v1/system", "", "", nil, "")
	if unauthorized.Code != 401 {
		t.Fatalf("system = %d", unauthorized.Code)
	}
	if len(events) != 2 {
		t.Fatalf("events = %+v", events)
	}
	for _, event := range events {
		if event.Type != "authorization_failure" || event.Module != "auth" || event.Target != "" || event.Outcome != "denied" {
			t.Fatalf("event = %+v", event)
		}
	}
}

func TestSettingsRequireAuthOriginCSRFAndValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	active := config.Preferences{Listen: "127.0.0.1:9876", CollectionInterval: "2s", HistoryRetention: "168h"}
	saved := active
	writes := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{
		SettingsRead: func(context.Context) (config.SettingsView, error) {
			return config.SettingsView{Active: active, Saved: saved, RestartRequired: active != saved}, nil
		},
		SettingsWrite: func(_ context.Context, p config.Preferences) (config.SettingsView, error) {
			writes++
			saved = p
			return config.SettingsView{Active: active, Saved: saved, RestartRequired: active != saved}, nil
		},
	})
	if got := request(h, "GET", "/api/v1/settings", "", "", nil, "").Code; got != 401 {
		t.Fatalf("GET without auth = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	cookies := login.Result().Cookies()
	if got := request(h, "GET", "/api/v1/settings", "", "", cookies, "").Code; got != 200 {
		t.Fatalf("GET with auth = %d", got)
	}
	valid := `{"listen":"127.0.0.1:8123","collection_interval":"5s","history_retention":"48h"}`
	if got := request(h, "PUT", "/api/v1/settings", "", valid, cookies, session.CSRF).Code; got != 403 {
		t.Fatalf("missing origin = %d", got)
	}
	if got := request(h, "PUT", "/api/v1/settings", "http://127.0.0.1:9876", valid, cookies, "wrong").Code; got != 403 {
		t.Fatalf("bad CSRF = %d", got)
	}
	unsafe := `{"listen":"0.0.0.0:8123","collection_interval":"5s","history_retention":"48h"}`
	if got := request(h, "PUT", "/api/v1/settings", "http://127.0.0.1:9876", unsafe, cookies, session.CSRF).Code; got != 400 {
		t.Fatalf("unsafe = %d", got)
	}
	invalidModules := `{"listen":"127.0.0.1:9876","collection_interval":"2s","history_retention":"168h","dashboard_landing":"Docker","hidden_modules":"Docker"}`
	if got := request(h, "PUT", "/api/v1/settings", "http://127.0.0.1:9876", invalidModules, cookies, session.CSRF).Code; got != 400 {
		t.Fatalf("invalid modules = %d", got)
	}
	if writes != 0 {
		t.Fatalf("unsafe requests wrote %d times", writes)
	}
	w := request(h, "PUT", "/api/v1/settings", "http://127.0.0.1:9876", valid, cookies, session.CSRF)
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"restart_required":true`)) || writes != 1 {
		t.Fatalf("valid = %d: %s, writes %d", w.Code, w.Body.String(), writes)
	}
}

func TestProcessTerminationRouteRequiresAuthCSRFConfirmationAndAudits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	var events []store.Event
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{
		TerminateProcess: func(_ context.Context, r management.ProcessRequest) error {
			called++
			if r.PID != 4500 {
				return errors.New("wrong pid")
			}
			return nil
		},
		Audit: func(_ context.Context, e store.Event) error { events = append(events, e); return nil },
	})
	valid := `{"pid":4500,"expected_name":"vite","expected_start_ticks":123,"confirmation":"TERMINATE 4500"}`
	if got := request(h, "POST", "/api/v1/processes/terminate", "http://127.0.0.1:9876", valid, nil, "").Code; got != 401 {
		t.Fatalf("no auth = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	cookies := login.Result().Cookies()
	if got := request(h, "POST", "/api/v1/processes/terminate", "", valid, cookies, session.CSRF).Code; got != 403 {
		t.Fatalf("no origin = %d", got)
	}
	if got := request(h, "POST", "/api/v1/processes/terminate", "http://127.0.0.1:9876", valid, cookies, "bad").Code; got != 403 {
		t.Fatalf("bad csrf = %d", got)
	}
	bad := `{"pid":4500,"expected_name":"vite","expected_start_ticks":123,"confirmation":"yes"}`
	if got := request(h, "POST", "/api/v1/processes/terminate", "http://127.0.0.1:9876", bad, cookies, session.CSRF).Code; got != 400 {
		t.Fatalf("bad confirmation = %d", got)
	}
	if called != 0 {
		t.Fatalf("called %d times", called)
	}
	w := request(h, "POST", "/api/v1/processes/terminate", "http://127.0.0.1:9876", valid, cookies, session.CSRF)
	if w.Code != 204 || called != 1 {
		t.Fatalf("valid = %d, called %d", w.Code, called)
	}
	if len(events) < 2 || events[len(events)-2].Type != "action_request" || events[len(events)-1].Type != "action_outcome" || events[len(events)-1].Outcome != "ok" {
		t.Fatalf("events = %+v", events)
	}
}

func TestProcessOutcomeAuditSurvivesClientCancellationAfterAction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var outcomes []store.Event
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{
		TerminateProcess: func(context.Context, management.ProcessRequest) error { cancel(); return nil },
		Audit: func(ctx context.Context, event store.Event) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if event.Type == "action_outcome" {
				outcomes = append(outcomes, event)
			}
			return nil
		},
	})
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:9876/api/v1/processes/terminate", strings.NewReader(`{"pid":4500,"expected_name":"vite","expected_start_ticks":123,"confirmation":"TERMINATE 4500"}`)).WithContext(ctx)
	r.Header.Set("Origin", "http://127.0.0.1:9876")
	r.Header.Set("X-CSRF-Token", session.CSRF)
	for _, cookie := range login.Result().Cookies() {
		r.AddCookie(cookie)
	}
	h.ServeHTTP(httptest.NewRecorder(), r)
	if len(outcomes) != 1 || outcomes[0].Outcome != "ok" {
		t.Fatalf("successful action lost outcome audit after cancellation: %+v", outcomes)
	}
}

func TestDockerActionRouteAllowsOnlyConfirmedNarrowOperations(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{DockerAction: func(_ context.Context, r management.DockerRequest) error {
		called++
		if r.Operation != "stop" || r.ID != id {
			t.Fatalf("wrong action %+v", r)
		}
		return nil
	}, Audit: func(context.Context, store.Event) error { return nil }})
	valid := `{"operation":"stop","id":"` + id + `","expected_name":"web","expected_image":"web:latest","expected_created":"2026-12-24T00:00:00Z","confirmation":"STOP ` + id + `"}`
	if got := request(h, "POST", "/api/v1/docker/action", "http://127.0.0.1:9876", valid, nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	cookies := login.Result().Cookies()
	if got := request(h, "POST", "/api/v1/docker/action", "", valid, cookies, session.CSRF).Code; got != 403 {
		t.Fatalf("missing origin = %d", got)
	}
	if got := request(h, "POST", "/api/v1/docker/action", "http://127.0.0.1:9876", valid, cookies, "bad").Code; got != 403 {
		t.Fatalf("bad CSRF = %d", got)
	}
	bad := strings.Replace(valid, `"stop"`, `"delete"`, 1)
	if got := request(h, "POST", "/api/v1/docker/action", "http://127.0.0.1:9876", bad, cookies, session.CSRF).Code; got != 400 {
		t.Fatalf("delete = %d", got)
	}
	if called != 0 {
		t.Fatalf("called %d invalid actions", called)
	}
	if got := request(h, "POST", "/api/v1/docker/action", "http://127.0.0.1:9876", valid, cookies, session.CSRF).Code; got != 204 || called != 1 {
		t.Fatalf("valid = %d called %d", got, called)
	}
}

func TestServiceActionRouteRequiresSessionCSRFAndConfirmation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{ServiceAction: func(_ context.Context, r management.ServiceRequest) error {
		called++
		if r.Operation != "stop" || r.Name != "demo.service" {
			t.Fatalf("action=%+v", r)
		}
		return nil
	}, Audit: func(context.Context, store.Event) error { return nil }})
	valid := `{"scope":"user","operation":"stop","name":"demo.service","expected_description":"Demo","expected_fragment_path":"/home/test/demo.service","confirmation":"STOP user:demo.service"}`
	endpoint := "/api/v1/services/action"
	origin := "http://127.0.0.1:9876"
	if got := request(h, "POST", endpoint, origin, valid, nil, "").Code; got != 401 {
		t.Fatalf("anonymous=%d", got)
	}
	login := request(h, "POST", "/api/v1/login", origin, `{"password":"correct horse battery staple"}`, nil, "")
	var session struct {
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	cookies := login.Result().Cookies()
	if got := request(h, "POST", endpoint, "", valid, cookies, session.CSRF).Code; got != 403 {
		t.Fatalf("origin=%d", got)
	}
	if got := request(h, "POST", endpoint, origin, valid, cookies, "bad").Code; got != 403 {
		t.Fatalf("csrf=%d", got)
	}
	bad := strings.Replace(valid, `"stop"`, `"disable"`, 1)
	if got := request(h, "POST", endpoint, origin, bad, cookies, session.CSRF).Code; got != 400 {
		t.Fatalf("invalid=%d", got)
	}
	if called != 0 {
		t.Fatalf("called=%d", called)
	}
	if got := request(h, "POST", endpoint, origin, valid, cookies, session.CSRF).Code; got != 204 || called != 1 {
		t.Fatalf("valid=%d called=%d", got, called)
	}
}

func TestDockerStatsRequiresSessionAndFullID(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{DockerStats: func(_ context.Context, target string) (docker.Stats, error) {
		called++
		if target != id {
			t.Fatalf("target=%q", target)
		}
		return docker.Stats{ID: id, MemoryUsedBytes: 500}, nil
	}})
	endpoint := "/api/v1/docker/stats?id=" + id
	if got := request(h, "GET", endpoint, "", "", nil, "").Code; got != 401 {
		t.Fatalf("anonymous=%d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	if got := request(h, "GET", "/api/v1/docker/stats?id=short", "", "", cookies, "").Code; got != 400 {
		t.Fatalf("short=%d", got)
	}
	if got := request(h, "GET", endpoint+"&bad=%", "", "", cookies, "").Code; got != 400 {
		t.Fatalf("malformed query=%d", got)
	}
	response := request(h, "GET", endpoint, "", "", cookies, "")
	if response.Code != 200 || called != 1 || !strings.Contains(response.Body.String(), `"memory_used_bytes":500`) {
		t.Fatalf("response=%d body=%s called=%d", response.Code, response.Body.String(), called)
	}
}

func TestDockerLogsRequiresSessionAndFullID(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{DockerLogs: func(_ context.Context, target string) (docker.Logs, error) {
		called++
		if target != id {
			t.Fatalf("target=%q", target)
		}
		return docker.Logs{ID: id, Text: "hello\n"}, nil
	}})
	endpoint := "/api/v1/docker/logs?id=" + id
	if got := request(h, "GET", endpoint, "", "", nil, "").Code; got != 401 {
		t.Fatalf("anonymous=%d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	if got := request(h, "GET", "/api/v1/docker/logs?id=short", "", "", cookies, "").Code; got != 400 {
		t.Fatalf("short=%d", got)
	}
	if got := request(h, "GET", endpoint+"&bad=%", "", "", cookies, "").Code; got != 400 {
		t.Fatalf("malformed query=%d", got)
	}
	response := request(h, "GET", endpoint, "", "", cookies, "")
	if response.Code != 200 || called != 1 || !strings.Contains(response.Body.String(), `"text":"hello\n"`) {
		t.Fatalf("response=%d body=%s called=%d", response.Code, response.Body.String(), called)
	}
}

func TestDockerStorageRequiresSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{DockerStorage: func(context.Context) (docker.DiskUsage, error) {
		called++
		return docker.DiskUsage{TotalBytes: 1000}, nil
	}})
	endpoint := "/api/v1/docker/storage"
	if got := request(h, "GET", endpoint, "", "", nil, "").Code; got != 401 {
		t.Fatalf("anonymous=%d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	response := request(h, "GET", endpoint, "", "", login.Result().Cookies(), "")
	if response.Code != 200 || called != 1 || !strings.Contains(response.Body.String(), `"total_bytes":1000`) {
		t.Fatalf("response=%d body=%s called=%d", response.Code, response.Body.String(), called)
	}
}

func TestServiceLogsRequireSessionAndValidTarget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{ServiceLogs: func(_ context.Context, scope, name string) (services.ServiceLogs, error) {
		called++
		if scope != "user" || name != "demo.service" {
			t.Fatalf("target=%s:%s", scope, name)
		}
		return services.ServiceLogs{Scope: scope, Name: name, Text: "hello\n"}, nil
	}})
	endpoint := "/api/v1/services/logs?scope=user&name=demo.service"
	if got := request(h, "GET", endpoint, "", "", nil, "").Code; got != 401 {
		t.Fatalf("anonymous=%d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	for _, bad := range []string{"?scope=user&name=-evil.service", "?scope=user&name=../demo.service", "?scope=bad&name=demo.service", "?scope=user&name=demo.service&bad=%"} {
		if got := request(h, "GET", "/api/v1/services/logs"+bad, "", "", cookies, "").Code; got != 400 {
			t.Fatalf("bad %s=%d", bad, got)
		}
	}
	response := request(h, "GET", endpoint, "", "", cookies, "")
	if response.Code != 200 || called != 1 || !strings.Contains(response.Body.String(), `"text":"hello\n"`) || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("response=%d body=%s called=%d", response.Code, response.Body.String(), called)
	}
}

func TestNetworkHistoryRequiresSessionAndBoundedQuery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	called := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{NetworkHistory: func(_ context.Context, name string, _ time.Time, limit int) ([]store.NetworkSample, error) {
		called++
		if name != "eth0" || limit != 1000 {
			t.Fatalf("query=%s %d", name, limit)
		}
		return []store.NetworkSample{{At: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), Name: name}}, nil
	}})
	endpoint := "/api/v1/network/history?name=eth0"
	if got := request(h, "GET", endpoint, "", "", nil, "").Code; got != 401 {
		t.Fatalf("anonymous=%d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	for _, bad := range []string{"?name=eth0&limit=10001", "?name=eth0&name=lo", "?name=%0A", "?name=eth0&extra=1", "?name=eth0&bad=%"} {
		if got := request(h, "GET", "/api/v1/network/history"+bad, "", "", cookies, "").Code; got != 400 {
			t.Fatalf("bad %s=%d", bad, got)
		}
	}
	response := request(h, "GET", endpoint, "", "", cookies, "")
	if response.Code != 200 || called != 1 || !strings.Contains(response.Body.String(), `"name":"eth0"`) {
		t.Fatalf("response=%d body=%s called=%d", response.Code, response.Body.String(), called)
	}
}

func TestServicesRouteRequiresSessionAndReportsUnavailableScope(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Services: func(context.Context) services.Snapshot {
		return services.Snapshot{System: services.Scope{Status: "available", Services: []services.Service{{Name: "demo.service", ActiveState: "active"}}, Running: 1}, User: services.Scope{Status: "permission_denied", Services: []services.Service{}}}
	}})
	if got := request(h, "GET", "/api/v1/services", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	w := request(h, "GET", "/api/v1/services", "", "", login.Result().Cookies(), "")
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"name":"demo.service"`)) || !bytes.Contains(w.Body.Bytes(), []byte(`"status":"permission_denied"`)) {
		t.Fatalf("services = %d: %s", w.Code, w.Body.String())
	}
}

func authenticatedHandler(t *testing.T) http.Handler {
	t.Helper()
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{})
}

func TestSystemRouteRequiresSessionAndReturnsRealCollectorData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	proc, etc := filepath.Join(root, "proc"), filepath.Join(root, "etc")
	write := func(path, value string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(proc, "meminfo"), "MemTotal: 1024 kB\nMemAvailable: 256 kB\nCached: 128 kB\nSwapTotal: 512 kB\nSwapFree: 384 kB\n")
	write(filepath.Join(proc, "uptime"), "123.5 12\n")
	write(filepath.Join(proc, "loadavg"), "0.1 0.2 0.3 1/10 1\n")
	write(filepath.Join(proc, "stat"), "cpu 100 0 100 800 0 0 0 0 0 0\n")
	write(filepath.Join(proc, "sys/kernel/osrelease"), "6.1-test\n")
	write(filepath.Join(etc, "os-release"), "PRETTY_NAME=Fixture Linux\n")
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{System: system.New(proc, etc)})
	if got := request(h, "GET", "/api/v1/system", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	if login.Code != 200 {
		t.Fatalf("login = %d", login.Code)
	}
	w := request(h, "GET", "/api/v1/system", "", "", login.Result().Cookies(), "")
	if w.Code != 200 {
		t.Fatalf("system = %d: %s", w.Code, w.Body.String())
	}
	var snapshot system.Snapshot
	if err := json.Unmarshal(w.Body.Bytes(), &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.OS != "Fixture Linux" || snapshot.MemoryTotalBytes != 1048576 || snapshot.CPUPercent != nil {
		t.Fatalf("snapshot = %+v", snapshot)
	}
}

func TestPortsRouteRequiresSessionAndReturnsLocalSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "net"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "net", "tcp"), []byte("header\n0: 0100007F:2694 00000000:0000 0A 0:0 0:0 0 1000 0 12345\n"), 0600); err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Ports: func(ctx context.Context) ([]ports.Socket, error) { return ports.Collect(ctx, root) }})
	if got := request(h, "GET", "/api/v1/ports", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	w := request(h, "GET", "/api/v1/ports", "", "", login.Result().Cookies(), "")
	if w.Code != 200 {
		t.Fatalf("ports = %d: %s", w.Code, w.Body.String())
	}
	var sockets []ports.Socket
	if err := json.Unmarshal(w.Body.Bytes(), &sockets); err != nil {
		t.Fatal(err)
	}
	if len(sockets) != 1 || sockets[0].Port != 9876 || sockets[0].Binding != "loopback" {
		t.Fatalf("sockets = %+v", sockets)
	}
}

func TestProcessesRouteRequiresSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Processes: func(context.Context) ([]processes.Process, error) {
		return []processes.Process{{PID: 42, Name: "dev-server", Owner: "user"}}, nil
	}})
	if got := request(h, "GET", "/api/v1/processes", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	w := request(h, "GET", "/api/v1/processes", "", "", login.Result().Cookies(), "")
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"pid":42`)) {
		t.Fatalf("processes = %d: %s", w.Code, w.Body.String())
	}
}

func TestStorageRouteRequiresSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Storage: func(context.Context) ([]storage.Mount, error) {
		return []storage.Mount{{MountPoint: "/", Filesystem: "ext4", Status: "available", Usage: &storage.Usage{TotalBytes: 1000, UsedBytes: 400}}}, nil
	}})
	if got := request(h, "GET", "/api/v1/storage", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	w := request(h, "GET", "/api/v1/storage", "", "", login.Result().Cookies(), "")
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"mount_point":"/"`)) {
		t.Fatalf("storage = %d: %s", w.Code, w.Body.String())
	}
}

func TestNetworkRouteRequiresSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{Network: func(context.Context) ([]network.Interface, error) {
		return []network.Interface{{Name: "lo", Status: "up", Addresses: []string{"127.0.0.1/8"}, CountersAvailable: true, ReceivedBytes: 100}}, nil
	}})
	if got := request(h, "GET", "/api/v1/network", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	w := request(h, "GET", "/api/v1/network", "", "", login.Result().Cookies(), "")
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"name":"lo"`)) {
		t.Fatalf("network = %d: %s", w.Code, w.Body.String())
	}
}

func TestHistoryAndActivityRoutesValidateRequests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{
		History: func(context.Context, time.Time, int) ([]store.MetricSample, error) {
			return []store.MetricSample{{At: at, MemoryUsedBytes: 100}}, nil
		},
		Activity: func(context.Context, string, int) ([]store.Event, error) {
			return []store.Event{{At: at, Type: "startup", Module: "app", Outcome: "ok"}}, nil
		},
	})
	if got := request(h, "GET", "/api/v1/history", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauth history=%d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	for _, path := range []string{
		"/api/v1/history?since=bad", "/api/v1/history?limit=1000000", "/api/v1/activity?limit=-1",
		"/api/v1/history?unexpected=1", "/api/v1/activity?unexpected=1",
		"/api/v1/history?limit=1&limit=2", "/api/v1/activity?module=app&module=system",
		"/api/v1/history?limit=1&bad=%", "/api/v1/activity?module=app&bad=%",
	} {
		if got := request(h, "GET", path, "", "", cookies, "").Code; got != 400 {
			t.Errorf("%s: %d", path, got)
		}
	}
	if w := request(h, "GET", "/api/v1/history?since=2026-12-01T00:00:00Z", "", "", cookies, ""); w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"memory_used_bytes":100`)) {
		t.Fatalf("history=%d: %s", w.Code, w.Body.String())
	}
	if w := request(h, "GET", "/api/v1/activity?module=app", "", "", cookies, ""); w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"type":"startup"`)) {
		t.Fatalf("activity=%d: %s", w.Code, w.Body.String())
	}
}

func TestAPIErrorsUseStructuredJSON(t *testing.T) {
	h := New("127.0.0.1:9876")
	check := func(h http.Handler, method, path, origin, body string, status int, code string) {
		t.Helper()
		w := request(h, method, path, origin, body, nil, "")
		if w.Code != status || w.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s: status=%d type=%q", path, w.Code, w.Header().Get("Content-Type"))
		}
		var response struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Error.Code != code || response.Error.Message == "" {
			t.Fatalf("%s: body=%q err=%v", path, w.Body.String(), err)
		}
	}
	for _, tc := range []struct {
		path   string
		method string
		status int
		code   string
	}{
		{path: "/api/v1/unknown", method: "GET", status: 404, code: "not_found"},
		{path: "/api/v1/health", method: "POST", status: 405, code: "method_not_allowed"},
	} {
		check(h, tc.method, tc.path, "", "", tc.status, tc.code)
	}
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	authenticated := NewWithAuth("127.0.0.1:9876", auth.NewManager(credential), Sources{})
	check(authenticated, "GET", "/api/v1/session", "", "", 401, "unauthorized")
	check(authenticated, "POST", "/api/v1/login", "", `{}`, 403, "forbidden")
	check(authenticated, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":`, 400, "bad_request")
}

func TestOnDemandReadFailuresAuditWithoutTargetsOrErrorDetails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	var events []store.Event
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(credential), Sources{
		HomeScan: func(context.Context) (storage.ScanResult, error) {
			return storage.ScanResult{}, errors.New("secret home path")
		},
		NetworkHistory: func(context.Context, string, time.Time, int) ([]store.NetworkSample, error) {
			return nil, errors.New("secret interface detail")
		},
		ServiceLogs: func(context.Context, string, string) (services.ServiceLogs, error) {
			return services.ServiceLogs{}, errors.New("secret journal detail")
		},
		DockerLogs: func(context.Context, string) (docker.Logs, error) {
			return docker.Logs{}, errors.New("No such container: secret target")
		},
		DockerStats: func(context.Context, string) (docker.Stats, error) {
			return docker.Stats{}, errors.New("secret stats detail")
		},
		DockerStorage: func(context.Context) (docker.DiskUsage, error) {
			return docker.DiskUsage{}, errors.New("secret storage detail")
		},
		Audit: func(_ context.Context, event store.Event) error { events = append(events, event); return nil },
	})
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	for _, tc := range []struct{ path, module string }{
		{"/api/v1/storage/home-scan", "storage"},
		{"/api/v1/network/history?name=eth0", "network"},
		{"/api/v1/services/logs?scope=user&name=demo.service", "services"},
		{"/api/v1/docker/logs?id=" + id, "docker"},
		{"/api/v1/docker/stats?id=" + id, "docker"},
		{"/api/v1/docker/storage", "docker"},
	} {
		if got := request(h, "GET", tc.path, "", "", cookies, "").Code; got != 503 {
			t.Fatalf("%s returned %d", tc.path, got)
		}
		if len(events) == 0 || events[len(events)-1].Type != "read_error" || events[len(events)-1].Module != tc.module || events[len(events)-1].Target != "" || events[len(events)-1].Outcome != "failed" {
			t.Fatalf("%s produced events %+v", tc.path, events)
		}
	}
	for range 20 {
		if got := request(h, "GET", "/api/v1/docker/logs?id="+id, "", "", cookies, "").Code; got != 503 {
			t.Fatalf("repeated read returned %d", got)
		}
	}
	if len(events) != 4 {
		t.Fatalf("wanted one bounded read error per module, got %+v", events)
	}
}

func TestCanceledOnDemandRequestDoesNotCreateReadError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reporter := newReadErrorReporter(func(context.Context, store.Event) error {
		t.Fatal("client cancellation was audited as module failure")
		return nil
	}, time.Now)
	reporter.Record(ctx, "docker")
}

func TestReadErrorReporterRetriesAfterCooldown(t *testing.T) {
	now := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	var events []store.Event
	reporter := newReadErrorReporter(func(_ context.Context, event store.Event) error { events = append(events, event); return nil }, func() time.Time { return now })
	reporter.Record(context.Background(), "docker")
	reporter.Record(context.Background(), "docker")
	if len(events) != 1 {
		t.Fatalf("duplicate read errors: %+v", events)
	}
	now = now.Add(5 * time.Minute)
	reporter.Record(context.Background(), "docker")
	if len(events) != 2 {
		t.Fatalf("read error did not reappear after cooldown: %+v", events)
	}
}

func request(h http.Handler, method, path, origin, body string, cookies []*http.Cookie, csrf string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:9876"+path, bytes.NewBufferString(body))
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if csrf != "" {
		r.Header.Set("X-CSRF-Token", csrf)
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestSessionLoginAndLogoutRequireOriginAndCSRF(t *testing.T) {
	h := authenticatedHandler(t)
	password := `{"password":"correct horse battery staple"}`
	if got := request(h, "GET", "/api/v1/session", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthenticated session = %d", got)
	}
	if got := request(h, "POST", "/api/v1/login", "", password, nil, "").Code; got != 403 {
		t.Fatalf("missing origin = %d", got)
	}
	if got := request(h, "POST", "/api/v1/login", "http://evil.test", password, nil, "").Code; got != 403 {
		t.Fatalf("hostile origin = %d", got)
	}
	if got := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"wrong"}`, nil, "").Code; got != 401 {
		t.Fatalf("wrong password = %d", got)
	}
	w := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", password, nil, "")
	if w.Code != 200 {
		t.Fatalf("login status = %d: %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("insecure cookies: %+v", cookies)
	}
	var result struct {
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.CSRF == "" {
		t.Fatalf("missing csrf: %v", err)
	}
	if got := request(h, "GET", "/api/v1/session", "", "", cookies, "").Code; got != 200 {
		t.Fatalf("session status = %d", got)
	}
	if got := request(h, "POST", "/api/v1/logout", "http://127.0.0.1:9876", "", cookies, "wrong").Code; got != 403 {
		t.Fatalf("bad csrf = %d", got)
	}
	if got := request(h, "POST", "/api/v1/logout", "http://127.0.0.1:9876", "", cookies, result.CSRF).Code; got != 204 {
		t.Fatalf("logout = %d", got)
	}
	if got := request(h, "GET", "/api/v1/session", "", "", cookies, "").Code; got != 401 {
		t.Fatalf("revoked session = %d", got)
	}
}

func TestLoginRejectsMalformedOrOversizedInput(t *testing.T) {
	h := authenticatedHandler(t)
	for _, body := range []string{`{`, `{"password":12}`, `{"password":"correct horse battery staple","extra":1}`, string(bytes.Repeat([]byte("a"), 4096))} {
		if got := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", body, nil, "").Code; got != 400 {
			t.Errorf("body size %d: %d", len(body), got)
		}
	}
}
