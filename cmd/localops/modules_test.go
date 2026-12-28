package main

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"localops/internal/auth"
	"localops/internal/config"
	"localops/internal/docker"
	"localops/internal/httpapi"
	"localops/internal/management"
	"localops/internal/network"
	"localops/internal/observability"
	"localops/internal/storage"
)

func TestDisabledModulesRemoveRoutesAndActions(t *testing.T) {
	sources := httpapi.Sources{Docker: func(context.Context) docker.Snapshot { return docker.Snapshot{} }, DockerDetails: func(context.Context, string) (docker.Details, error) { return docker.Details{}, nil }, DockerAction: func(context.Context, management.DockerRequest) error { return nil }, Network: func(context.Context) ([]network.Interface, error) { return nil, nil }, Partitions: func(context.Context) ([]storage.Partition, error) { return nil, nil }, PortBaselineRead: func(context.Context) (observability.PortBaselineView, error) {
		return observability.PortBaselineView{}, nil
	}, PortBaselineSave: func(context.Context) (observability.PortBaselineView, error) {
		return observability.PortBaselineView{}, nil
	}}
	applyDisabledModules(config.Config{DisabledModules: "Docker,Network,Storage,Ports"}, &sources)
	if sources.Docker != nil || sources.DockerDetails != nil || sources.DockerAction != nil || sources.Network != nil || sources.Partitions != nil || sources.PortBaselineRead != nil || sources.PortBaselineSave != nil {
		t.Fatal("disabled module remained reachable")
	}
	path := filepath.Join(t.TempDir(), "credential.json")
	if err := auth.Create(path, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	credential, err := auth.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	handler := httpapi.NewWithAuth("127.0.0.1:9876", auth.NewManager(credential), sources)
	for _, path := range []string{"/api/v1/docker", "/api/v1/docker/details", "/api/v1/docker/stats", "/api/v1/docker/action", "/api/v1/network", "/api/v1/network/history", "/api/v1/storage/partitions", "/api/v1/ports/baseline"} {
		req := httptest.NewRequest("GET", "http://127.0.0.1:9876"+path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != 404 {
			t.Fatalf("%s returned %d", path, response.Code)
		}
	}
}
