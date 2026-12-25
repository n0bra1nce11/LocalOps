package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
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

type blockingStreamSampler struct {
	calls   atomic.Int32
	release <-chan struct{}
}

type countingStreamSampler struct{ calls atomic.Int32 }

func (s *countingStreamSampler) Snapshot(context.Context) (system.Snapshot, error) {
	s.calls.Add(1)
	return system.Snapshot{Hostname: "shared", Timestamp: time.Now().UTC()}, nil
}

func TestSystemStreamHubStopsWithoutSubscribersAndRestarts(t *testing.T) {
	sampler := &countingStreamSampler{}
	hub := newSystemStreamHub(sampler, 10*time.Millisecond, nil, newReadErrorReporter(nil, time.Now))
	first := hub.subscribe()
	select {
	case <-first:
	case <-time.After(time.Second):
		t.Fatal("first subscriber received no sample")
	}
	hub.unsubscribe(first)
	time.Sleep(25 * time.Millisecond)
	stoppedAt := sampler.calls.Load()
	time.Sleep(35 * time.Millisecond)
	if got := sampler.calls.Load(); got != stoppedAt {
		t.Fatalf("collector continued without subscribers: %d -> %d", stoppedAt, got)
	}
	second := hub.subscribe()
	select {
	case <-second:
	case <-time.After(time.Second):
		t.Fatal("new subscriber received no sample")
	}
	hub.unsubscribe(second)
	if got := sampler.calls.Load(); got <= stoppedAt {
		t.Fatalf("collector did not restart: %d -> %d", stoppedAt, got)
	}
}

func (s *blockingStreamSampler) Snapshot(ctx context.Context) (system.Snapshot, error) {
	s.calls.Add(1)
	select {
	case <-s.release:
		return system.Snapshot{Hostname: "shared", Timestamp: time.Now().UTC()}, nil
	case <-ctx.Done():
		return system.Snapshot{}, ctx.Err()
	}
}

func TestConcurrentSystemStreamsShareOneCollection(t *testing.T) {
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
	release := make(chan struct{})
	sampler := &blockingStreamSampler{release: release}
	h := NewWithAuth("127.0.0.1:9876", manager, Sources{System: sampler, SystemStreamInterval: 100 * time.Millisecond})
	cancels := make([]context.CancelFunc, 4)
	done := make([]chan struct{}, 4)
	for i := range done {
		ctx, cancel := context.WithCancel(context.Background())
		cancels[i] = cancel
		r := httptest.NewRequest("GET", "http://127.0.0.1:9876/api/v1/system/events", nil).WithContext(ctx)
		r.AddCookie(&http.Cookie{Name: "localops_session", Value: token})
		done[i] = make(chan struct{})
		go func(closed chan struct{}) { h.ServeHTTP(httptest.NewRecorder(), r); close(closed) }(done[i])
	}
	defer func() {
		close(release)
		for _, cancel := range cancels {
			cancel()
		}
		for _, closed := range done {
			<-closed
		}
	}()
	deadline := time.After(time.Second)
	for sampler.calls.Load() == 0 {
		select {
		case <-deadline:
			t.Fatal("no system collection started")
		case <-time.After(time.Millisecond):
		}
	}
	time.Sleep(50 * time.Millisecond)
	got := sampler.calls.Load()
	if got != 1 {
		t.Fatalf("four subscribers caused %d concurrent system collections", got)
	}
}

func TestSystemStreamStopsWorkerOnApplicationShutdown(t *testing.T) {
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
	shutdown := make(chan struct{})
	sampler := &countingStreamSampler{}
	h := NewWithAuth("127.0.0.1:9876", manager, Sources{System: sampler, SystemStreamInterval: 10 * time.Millisecond, StreamShutdown: shutdown})
	r := httptest.NewRequest("GET", "http://127.0.0.1:9876/api/v1/system/events", nil)
	r.AddCookie(&http.Cookie{Name: "localops_session", Value: token})
	done := make(chan struct{})
	go func() { h.ServeHTTP(httptest.NewRecorder(), r); close(done) }()
	deadline := time.After(time.Second)
	for sampler.calls.Load() == 0 {
		select {
		case <-deadline:
			close(shutdown)
			t.Fatal("stream worker did not start")
		case <-time.After(time.Millisecond):
		}
	}
	close(shutdown)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stream did not close on application shutdown")
	}
	stoppedAt := sampler.calls.Load()
	time.Sleep(30 * time.Millisecond)
	if got := sampler.calls.Load(); got != stoppedAt {
		t.Fatalf("worker collected after shutdown: %d -> %d", stoppedAt, got)
	}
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
