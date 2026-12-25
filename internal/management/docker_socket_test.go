package management

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moby/moby/client"
)

// This fixture is a private Unix socket under t.TempDir. It never opens the
// host Docker socket or starts, stops or inspects a real container.
func TestDockerPolicyUsesOnlyDisposableSocketLifecycleEndpoint(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "docker.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	var mu sync.Mutex
	var calls []string
	inspectPath := "/v1.45/containers/" + fixtureDockerID + "/json"
	stopPath := "/v1.45/containers/" + fixtureDockerID + "/stop"
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.Path)
		mu.Unlock()
		switch {
		case r.Method == http.MethodGet && r.URL.Path == inspectPath:
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"Id":%q,"Name":"/web","Created":"2026-12-24T00:00:00Z","Config":{"Image":"web:latest"},"State":{"Status":"running"}}`, fixtureDockerID)
		case r.Method == http.MethodPost && r.URL.Path == stopPath:
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "unexpected Docker SDK request", http.StatusNotFound)
		}
	})}
	defer server.Close()
	go func() { _ = server.Serve(listener) }()
	adapter := DockerActionAdapter{Open: func() (DockerActionClient, error) {
		return client.NewClientWithOpts(client.WithHost("unix://"+socket), client.WithAPIVersion("1.45"))
	}}
	policy := DockerPolicy{CurrentUID: os.Getuid(), AllowedIDs: map[string]bool{fixtureDockerID: true}, Inspect: adapter.Inspect, Action: adapter.Action}
	if policy.CurrentUID == 0 {
		policy.CurrentUID = 1000 // The fixture represents an unprivileged app; no host privilege is used.
	}
	request := DockerRequest{Operation: "stop", ID: fixtureDockerID, ExpectedName: "web", ExpectedImage: "web:latest", ExpectedCreated: "2026-12-24T00:00:00Z", Confirmation: "STOP " + fixtureDockerID}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	changed := request
	changed.ExpectedName = "different"
	if err := policy.Execute(ctx, changed); err == nil {
		t.Fatal("changed identity accepted")
	}
	badConfirmation := request
	badConfirmation.Confirmation = "yes"
	if err := policy.Execute(ctx, badConfirmation); err == nil {
		t.Fatal("missing typed confirmation accepted")
	}
	if err := policy.Execute(ctx, request); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	got := strings.Join(calls, "\n")
	mu.Unlock()
	if got != "GET "+inspectPath+"\nGET "+inspectPath+"\nPOST "+stopPath {
		t.Fatalf("unexpected SDK requests:\n%s", got)
	}
}
