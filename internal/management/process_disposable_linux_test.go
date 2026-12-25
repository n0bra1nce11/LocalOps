package management

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"
	"time"

	"errors"
	"golang.org/x/sys/unix"
	"localops/internal/processes"
)

// The only process signaled here is a child started by this test. It never
// targets an existing host process or service.
func TestDisposableProcessHelper(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_DISPOSABLE_CHILD") != "1" {
		return
	}
	time.Sleep(30 * time.Second)
}

func TestRealPidfdTerminatesOnlyConfirmedDisposableChild(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("the process policy intentionally rejects root")
	}
	command := exec.Command(os.Args[0], "-test.run=^TestDisposableProcessHelper$")
	command.Env = append(os.Environ(), "LOCALOPS_TEST_DISPOSABLE_CHILD=1")
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	waited := false
	defer func() {
		if !waited {
			_ = command.Process.Kill()
			<-done
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	identity, err := processes.ReadIdentity(ctx, "/proc", command.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	initial := ProcessIdentity{PID: identity.PID, PPID: identity.PPID, UID: identity.UID, Name: identity.Name, StartTicks: identity.StartTicks}
	if initial.PPID != os.Getpid() || initial.UID != os.Getuid() || initial.StartTicks == 0 {
		t.Fatalf("unexpected disposable child identity: %+v", initial)
	}
	adapter := NewProcessAdapter()
	policy := ProcessPolicy{
		CurrentUID: os.Getuid(), SelfPID: os.Getpid(), AllowedNames: map[string]bool{initial.Name: true},
		Lookup: func(ctx context.Context, pid int) (ProcessIdentity, error) {
			item, err := processes.ReadIdentity(ctx, "/proc", pid)
			if err != nil {
				return ProcessIdentity{}, err
			}
			return ProcessIdentity{PID: item.PID, PPID: item.PPID, UID: item.UID, Name: item.Name, StartTicks: item.StartTicks}, nil
		},
		Terminate: adapter.Terminate,
	}
	request := ProcessRequest{PID: initial.PID, ExpectedName: initial.Name, ExpectedStartTicks: initial.StartTicks, Confirmation: "TERMINATE " + strconv.Itoa(initial.PID)}
	changed := request
	changed.ExpectedStartTicks++
	if err := policy.Execute(ctx, changed); err == nil {
		t.Fatal("stale process identity accepted")
	}
	select {
	case err := <-done:
		t.Fatalf("disposable child exited after rejected request: %v", err)
	default:
	}
	if err := policy.Execute(ctx, request); err != nil {
		if errors.Is(err, unix.ENOSYS) {
			t.Skipf("pidfd is unavailable: %v", err)
		}
		t.Fatal(err)
	}
	select {
	case err := <-done:
		waited = true
		exitError, ok := err.(*exec.ExitError)
		if !ok || exitError.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGTERM {
			t.Fatalf("child exited without SIGTERM: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("disposable child did not stop after SIGTERM")
	}
}
