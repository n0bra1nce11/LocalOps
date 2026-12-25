package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"localops/internal/auth"
	"localops/internal/docker"
	"localops/internal/store"
)

func TestDockerDetailsRequireSessionAndExactTarget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	started := time.Date(2026, 12, 24, 10, 1, 0, 0, time.UTC)
	calls := 0
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{DockerDetails: func(_ context.Context, target string) (docker.Details, error) {
		calls++
		if target != id {
			t.Fatalf("unexpected target %q", target)
		}
		return docker.Details{ID: id, State: "running", StartedAt: &started}, nil
	}})
	url := "/api/v1/docker/details?id=" + id
	if got := request(h, http.MethodGet, url, "", "", nil, "").Code; got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated = %d", got)
	}
	login := request(h, http.MethodPost, "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	for _, invalid := range []string{"/api/v1/docker/details?id=short", url + "&extra=1", url + "&id=" + id, "/api/v1/docker/details?id=%GG"} {
		if got := request(h, http.MethodGet, invalid, "", "", cookies, "").Code; got != http.StatusBadRequest {
			t.Fatalf("%s = %d", invalid, got)
		}
	}
	if got := request(h, http.MethodPost, url, "http://127.0.0.1:9876", "", cookies, "").Code; got != http.StatusMethodNotAllowed {
		t.Fatalf("POST = %d", got)
	}
	w := request(h, http.MethodGet, url, "", "", cookies, "")
	if w.Code != http.StatusOK || calls != 1 {
		t.Fatalf("details = %d %s, calls=%d", w.Code, w.Body.String(), calls)
	}
	var detail docker.Details
	if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.ID != id || detail.StartedAt == nil || !detail.StartedAt.Equal(started) {
		t.Fatalf("details = %+v", detail)
	}
}

func TestDockerDetailsFailureDoesNotDiscloseInspectError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil { t.Fatal(err) }
	cred, err := auth.Open(path)
	if err != nil { t.Fatal(err) }
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	var events []store.Event
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{
		DockerDetails: func(context.Context, string) (docker.Details, error) { return docker.Details{}, errors.New("secret inspect path") },
		Audit: func(_ context.Context, event store.Event) error { events=append(events,event); return nil },
	})
	login := request(h, http.MethodPost, "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	w := request(h, http.MethodGet, "/api/v1/docker/details?id="+id, "", "", login.Result().Cookies(), "")
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), "secret") { t.Fatalf("details error = %d %s", w.Code, w.Body.String()) }
	if len(events)!=1 || events[0].Type!="read_error" || events[0].Module!="docker" || events[0].Target!="" { t.Fatalf("audit = %+v", events) }
}
