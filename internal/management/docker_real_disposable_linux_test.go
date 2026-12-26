package management

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/client"
)

// scripts/test_disposable_docker.py starts the only daemon this test may use.
// Ordinary go test runs skip without its private, short-lived socket.
func TestDockerPolicyWithPrivateDaemon(t *testing.T) {
	root := os.Getenv("LOCALOPS_DISPOSABLE_DOCKER_ROOT")
	id := os.Getenv("LOCALOPS_DISPOSABLE_DOCKER_ID")
	if root == "" || id == "" {
		t.Skip("disposable Docker daemon not running")
	}
	if !strings.HasPrefix(filepath.Base(root), "localops-docker-action-") || !ValidDockerID(id) {
		t.Fatal("invalid disposable Docker fixture")
	}
	socket := filepath.Join(root, "docker.sock")
	info, err := os.Lstat(socket)
	if err != nil || info.Mode()&os.ModeSocket == 0 {
		t.Fatal("private Docker socket missing")
	}
	adapter := DockerActionAdapter{Open: func() (DockerActionClient, error) {
		return client.NewClientWithOpts(client.WithHost("unix://"+socket), client.WithAPIVersionNegotiation())
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	identity, err := adapter.Inspect(ctx, id)
	if err != nil || identity.State != "created" {
		t.Fatalf("initial container = %+v, %v", identity, err)
	}
	policy := DockerPolicy{CurrentUID: 1000, AllowedIDs: map[string]bool{id: true}, Inspect: adapter.Inspect, Action: adapter.Action}
	request := DockerRequest{Operation: "start", ID: id, ExpectedName: identity.Name, ExpectedImage: identity.Image, ExpectedCreated: identity.Created, Confirmation: "START " + id}
	bad := request
	bad.Confirmation = "yes"
	if err := policy.Execute(ctx, bad); err == nil {
		t.Fatal("start without exact confirmation accepted")
	}
	bad = request
	bad.ExpectedName = "other"
	if err := policy.Execute(ctx, bad); err == nil {
		t.Fatal("changed container identity accepted")
	}
	if err := policy.Execute(ctx, request); err != nil {
		t.Fatalf("start: %v", err)
	}
	identity, err = adapter.Inspect(ctx, id)
	if err != nil || identity.State != "running" {
		t.Fatalf("after start: %+v, %v", identity, err)
	}
	request.Operation = "stop"
	request.Confirmation = "STOP " + id
	if err := policy.Execute(ctx, request); err != nil {
		t.Fatalf("stop: %v", err)
	}
	identity, err = adapter.Inspect(ctx, id)
	if err != nil || identity.State != "exited" {
		t.Fatalf("final container = %+v, %v", identity, err)
	}
}
