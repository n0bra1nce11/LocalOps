package httpapi

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"localops/internal/auth"
	"localops/internal/config"
	"localops/internal/network"
	"localops/internal/ports"
	"localops/internal/processes"
	"localops/internal/storage"
	"localops/internal/store"
	"localops/internal/system"
)

type failingSystemCollector struct{}

func (failingSystemCollector) Snapshot(context.Context) (system.Snapshot, error) {
	return system.Snapshot{}, errors.New("sensitive system error")
}

func TestCoreReadFailuresProduceBoundedActivity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	fail := errors.New("sensitive read error")
	var events []store.Event
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(credential), Sources{
		System:       failingSystemCollector{},
		History:      func(context.Context, time.Time, int) ([]store.MetricSample, error) { return nil, fail },
		Activity:     func(context.Context, string, int) ([]store.Event, error) { return nil, fail },
		Network:      func(context.Context) ([]network.Interface, error) { return nil, fail },
		Storage:      func(context.Context) ([]storage.Mount, error) { return nil, fail },
		Processes:    func(context.Context) ([]processes.Process, error) { return nil, fail },
		Ports:        func(context.Context) ([]ports.Socket, error) { return nil, fail },
		SettingsRead: func(context.Context) (config.SettingsView, error) { return config.SettingsView{}, fail },
		Audit:        func(_ context.Context, event store.Event) error { events = append(events, event); return nil },
	})
	login := request(h, http.MethodPost, "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	cookies := login.Result().Cookies()
	for _, tc := range []struct{ path, module string }{
		{"/api/v1/system", "system"},
		{"/api/v1/history", "history"},
		{"/api/v1/activity", "activity"},
		{"/api/v1/network", "network"},
		{"/api/v1/storage", "storage"},
		{"/api/v1/processes", "processes"},
		{"/api/v1/ports", "ports"},
		{"/api/v1/settings", "settings"},
	} {
		for range 2 {
			if got := request(h, http.MethodGet, tc.path, "", "", cookies, "").Code; got != http.StatusServiceUnavailable {
				t.Fatalf("%s returned %d", tc.path, got)
			}
		}
		if len(events) == 0 || events[len(events)-1].Module != tc.module {
			t.Fatalf("%s missing audit event: %+v", tc.path, events)
		}
	}
	if len(events) != 8 {
		t.Fatalf("core read failures should coalesce by module: %+v", events)
	}
	for _, event := range events {
		if event.Type != "read_error" || event.Outcome != "failed" || event.Target != "" {
			t.Fatalf("read audit leaked detail: %+v", event)
		}
	}
}
