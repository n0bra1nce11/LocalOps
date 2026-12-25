package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"localops/internal/auth"
	"localops/internal/store"
	"localops/internal/system"
)

func TestSystemStreamReadErrorsAreCoalesced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	manager := auth.NewManager(cred)
	token, _, ok := manager.Login("correct horse battery staple")
	if !ok {
		t.Fatal("login denied")
	}
	events := make(chan store.Event, 4)
	h := NewWithAuth("127.0.0.1:9876", manager, Sources{
		System: failingSystemCollector{}, SystemStreamInterval: 10 * time.Millisecond,
		Audit: func(_ context.Context, event store.Event) error { events <- event; return nil },
	})
	ctx, cancel := context.WithCancel(context.Background())
	r := httptest.NewRequest("GET", "http://127.0.0.1:9876/api/v1/system/events", nil).WithContext(ctx)
	r.AddCookie(&http.Cookie{Name: "localops_session", Value: token})
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { h.ServeHTTP(w, r); close(done) }()
	select {
	case event := <-events:
		if event.Type != "read_error" || event.Module != "system" || event.Outcome != "failed" || event.Target != "" {
			t.Fatalf("unexpected stream audit: %+v", event)
		}
	case <-time.After(time.Second):
		cancel()
		t.Fatal("stream error was not audited")
	}
	time.Sleep(35 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stream did not stop after cancellation")
	}
	if len(events) != 0 || !strings.Contains(w.Body.String(), "event: unavailable") {
		t.Fatalf("stream errors not coalesced or unavailable event missing: events=%d body=%q", len(events), w.Body.String())
	}
}

type streamSampler struct{}

func (streamSampler) Snapshot(context.Context) (system.Snapshot, error) {
	return system.Snapshot{Hostname: "fixture", Timestamp: time.Now().UTC()}, nil
}

func TestSystemStreamStopsWhenSessionIsRevoked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	manager := auth.NewManager(cred)
	token, csrf, ok := manager.Login("correct horse battery staple")
	if !ok {
		t.Fatal("login denied")
	}
	h := NewWithAuth("127.0.0.1:9876", manager, Sources{System: streamSampler{}, SystemStreamInterval: 10 * time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := httptest.NewRequest("GET", "http://127.0.0.1:9876/api/v1/system/events", nil).WithContext(ctx)
	r.AddCookie(&http.Cookie{Name: "localops_session", Value: token})
	done := make(chan struct{})
	go func() { h.ServeHTTP(httptest.NewRecorder(), r); close(done) }()
	time.Sleep(30 * time.Millisecond)
	if !manager.Logout(token, csrf) {
		t.Fatal("logout denied")
	}
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("stream stayed open after logout")
	}
}

func TestSystemStreamRequiresSessionAndEmitsBoundedEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	cred, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(cred), Sources{System: streamSampler{}, SystemStreamInterval: time.Millisecond * 20})
	if got := request(h, "GET", "/api/v1/system/events", "", "", nil, "").Code; got != 401 {
		t.Fatalf("unauthorized = %d", got)
	}
	login := request(h, "POST", "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	ctx, cancel := context.WithCancel(context.Background())
	r := httptest.NewRequest("GET", "http://127.0.0.1:9876/api/v1/system/events", nil).WithContext(ctx)
	for _, cookie := range login.Result().Cookies() {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { h.ServeHTTP(w, r); close(done) }()
	time.Sleep(60 * time.Millisecond)
	cancel()
	<-done
	if w.Code != 200 || !strings.Contains(w.Body.String(), "event: system\n") || !strings.Contains(w.Body.String(), `"hostname":"fixture"`) || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("stream = %d %s", w.Code, w.Body.String())
	}
}
