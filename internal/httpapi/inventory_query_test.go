package httpapi

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"

	"localops/internal/auth"
	"localops/internal/config"
	"localops/internal/docker"
	"localops/internal/network"
	"localops/internal/ports"
	"localops/internal/processes"
	"localops/internal/services"
	"localops/internal/storage"
	"localops/internal/system"
)

func TestInventoryReadsRejectUnexpectedQueries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := NewWithAuth("127.0.0.1:9876", auth.NewManager(credential), Sources{
		System:       system.New("/missing", "/missing"),
		Docker:       func(context.Context) docker.Snapshot { return docker.Snapshot{} },
		Services:     func(context.Context) services.Snapshot { return services.Snapshot{} },
		Storage:      func(context.Context) ([]storage.Mount, error) { return nil, nil },
		Network:      func(context.Context) ([]network.Interface, error) { return nil, nil },
		Ports:        func(context.Context) ([]ports.Socket, error) { return nil, nil },
		Processes:    func(context.Context) ([]processes.Process, error) { return nil, nil },
		SettingsRead: func(context.Context) (config.SettingsView, error) { return config.SettingsView{}, nil },
	})
	login := request(h, http.MethodPost, "/api/v1/login", "http://127.0.0.1:9876", `{"password":"correct horse battery staple"}`, nil, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login = %d", login.Code)
	}
	cookies := login.Result().Cookies()
	for _, route := range []string{"/api/v1/system", "/api/v1/docker", "/api/v1/services", "/api/v1/storage", "/api/v1/network", "/api/v1/ports", "/api/v1/processes", "/api/v1/settings"} {
		t.Run(route, func(t *testing.T) {
			if got := request(h, http.MethodGet, route+"?unused=1", "", "", nil, "").Code; got != http.StatusUnauthorized {
				t.Fatalf("unauthenticated query = %d", got)
			}
			for _, query := range []string{"?unused=1", "?bad=%"} {
				if got := request(h, http.MethodGet, route+query, "", "", cookies, "").Code; got != http.StatusBadRequest {
					t.Errorf("%s response = %d", query, got)
				}
			}
		})
	}
}
