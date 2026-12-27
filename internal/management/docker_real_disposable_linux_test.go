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
	if os.Getenv("LOCALOPS_DISPOSABLE_DOCKER_FIXTURE") != "1" {
		t.Fatal("real Docker action requires explicit fixture opt-in")
	}
	marker, err := os.ReadFile(filepath.Join(root, ".localops-fixture"))
	if err != nil {
		t.Fatal("disposable Docker fixture marker missing")
	}
	currentUID := os.Getuid()
	switch string(marker) {
	case "private-vm\n":
		if !disposableVMOptIn() || currentUID == 0 || os.Geteuid() != currentUID {
			t.Fatal("VM Docker fixture requires an unprivileged account in an opted-in VM")
		}
	case "private-userns\n":
		mapping, err := os.ReadFile("/proc/self/uid_map")
		if err != nil || currentUID != 0 || !privateNonRootUserNamespace(string(mapping)) || os.Getenv("LOCALOPS_DISPOSABLE_DOCKER_RESTART") == "1" {
			t.Fatal("local Docker fixture requires a private non-root user namespace")
		}
		currentUID = 1000 // The policy test models an unprivileged user inside the private namespace.
	default:
		t.Fatal("unknown disposable Docker fixture marker")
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
	policy := DockerPolicy{CurrentUID: currentUID, AllowedIDs: map[string]bool{id: true}, Inspect: adapter.Inspect, Action: adapter.Action}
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
	if os.Getenv("LOCALOPS_DISPOSABLE_DOCKER_RESTART") == "1" {
		request.Operation = "restart"
		request.Confirmation = "RESTART " + id
		if err := policy.Execute(ctx, request); err != nil {
			t.Fatalf("restart: %v", err)
		}
		identity, err = adapter.Inspect(ctx, id)
		if err != nil || identity.State != "running" {
			t.Fatalf("after restart: %+v, %v", identity, err)
		}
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

func privateNonRootUserNamespace(mapping string) bool {
	fields := strings.Fields(mapping)
	return len(fields) >= 3 && fields[0] == "0" && fields[1] != "0"
}
