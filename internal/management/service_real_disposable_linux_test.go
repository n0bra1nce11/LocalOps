package management

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// This optional test only operates on a uniquely named, test-owned user unit
// staged by scripts/test_disposable_systemd_vm.sh in an expendable VM.
func TestServicePolicyWithDisposableUserManager(t *testing.T) {
	name := os.Getenv("LOCALOPS_DISPOSABLE_SYSTEMD_UNIT")
	path := os.Getenv("LOCALOPS_DISPOSABLE_SYSTEMD_PATH")
	if name == "" || path == "" {
		t.Skip("disposable systemd unit not staged")
	}
	if !disposableVMOptIn() {
		t.Fatal("real service action requires explicit disposable VM opt-in")
	}
	if os.Getuid() == 0 || !strings.HasPrefix(name, "lo-v1-fixture-") || !ValidServiceName(name) {
		t.Fatal("unsafe disposable unit identity")
	}
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" || filepath.Dir(path) != filepath.Join(runtimeDir, "systemd", "user") || filepath.Base(path) != name {
		t.Fatal("unit path is outside the user runtime directory")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		t.Fatal("unit file is not test-owned")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Getuid() {
		t.Fatal("unit file is not test-owned")
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "Description=LocalOps disposable manager fixture") {
		t.Fatal("unit file lacks disposable marker")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	adapter := NewServiceActionAdapter()
	policy := ServicePolicy{CurrentUID: os.Getuid(), Allowed: map[string]bool{"user:" + name: true}, Inspect: adapter.Inspect, Action: adapter.Action}
	identity, err := adapter.Inspect(ctx, "user", name)
	if err != nil || identity.Name != name || identity.FragmentPath != path || identity.ActiveState != "inactive" {
		t.Fatalf("initial unit identity = %+v, %v", identity, err)
	}
	request := ServiceRequest{Scope: "user", Operation: "start", Name: name, ExpectedDescription: identity.Description, ExpectedFragmentPath: path, Confirmation: "START user:" + name}
	bad := request
	bad.Confirmation = "yes"
	if err := policy.Execute(ctx, bad); err == nil {
		t.Fatal("start without typed confirmation accepted")
	}
	bad = request
	bad.ExpectedFragmentPath = filepath.Join(filepath.Dir(path), "different.service")
	if err := policy.Execute(ctx, bad); err == nil {
		t.Fatal("changed unit path accepted")
	}
	for _, operation := range []string{"start", "restart", "stop"} {
		request.Operation = operation
		request.Confirmation = strings.ToUpper(operation) + " user:" + name
		if err := policy.Execute(ctx, request); err != nil {
			t.Fatalf("%s: %v", operation, err)
		}
		identity, err = adapter.Inspect(ctx, "user", name)
		want := "active"
		if operation == "stop" {
			want = "inactive"
		}
		if err != nil || identity.ActiveState != want {
			t.Fatalf("after %s: %+v, %v", operation, identity, err)
		}
	}
}

func disposableVMOptIn() bool {
	if os.Getenv("LOCALOPS_DISPOSABLE_VM") != "1" {
		return false
	}
	return exec.Command("systemd-detect-virt", "--vm").Run() == nil
}
