package management

import (
	"context"
	"errors"
	"strconv"
	"testing"
)

func TestProcessTerminationPolicyRequiresExactIdentityAndExplicitConfirmation(t *testing.T) {
	identity := ProcessIdentity{PID: 4500, PPID: 4000, UID: 1000, Name: "vite", StartTicks: 123456}
	signaled := 0
	policy := ProcessPolicy{CurrentUID: 1000, SelfPID: 5000, AllowedNames: map[string]bool{"vite": true}, Lookup: func(context.Context, int) (ProcessIdentity, error) { return identity, nil }, Terminate: func(context.Context, ProcessIdentity) error { signaled++; return nil }}
	valid := ProcessRequest{PID: 4500, ExpectedName: "vite", ExpectedStartTicks: 123456, Confirmation: "TERMINATE 4500"}
	for _, request := range []ProcessRequest{
		{PID: 4500, ExpectedName: "vite", ExpectedStartTicks: 123456},
		{PID: 4500, ExpectedName: "vite", ExpectedStartTicks: 123455, Confirmation: "TERMINATE 4500"},
		{PID: 4500, ExpectedName: "node", ExpectedStartTicks: 123456, Confirmation: "TERMINATE 4500"},
		{PID: 4500, ExpectedName: "vite", ExpectedStartTicks: 123456, Confirmation: "TERMINATE 1234"},
	} {
		if err := policy.Execute(context.Background(), request); err == nil {
			t.Fatalf("accepted %+v", request)
		}
	}
	if signaled != 0 {
		t.Fatalf("signaled %d invalid targets", signaled)
	}
	if err := policy.Execute(context.Background(), valid); err != nil {
		t.Fatal(err)
	}
	if signaled != 1 {
		t.Fatalf("signaled %d", signaled)
	}
}

func TestProcessTerminationPolicyBlocksProtectedAndForeignTargets(t *testing.T) {
	for _, identity := range []ProcessIdentity{
		{PID: 1, PPID: 0, UID: 1000, Name: "vite", StartTicks: 1},
		{PID: 5000, PPID: 100, UID: 1000, Name: "vite", StartTicks: 1},
		{PID: 4500, PPID: 1, UID: 0, Name: "vite", StartTicks: 1},
		{PID: 4500, PPID: 1, UID: 1001, Name: "vite", StartTicks: 1},
		{PID: 4500, PPID: 1, UID: 1000, Name: "systemd", StartTicks: 1},
	} {
		policy := ProcessPolicy{CurrentUID: 1000, SelfPID: 5000, AllowedNames: map[string]bool{"vite": true, "systemd": true}, Lookup: func(context.Context, int) (ProcessIdentity, error) { return identity, nil }, Terminate: func(context.Context, ProcessIdentity) error { t.Fatal("protected process signaled"); return nil }}
		if err := policy.Execute(context.Background(), ProcessRequest{PID: identity.PID, ExpectedName: identity.Name, ExpectedStartTicks: 1, Confirmation: "TERMINATE " + strconv.Itoa(identity.PID)}); err == nil {
			t.Fatalf("accepted %+v", identity)
		}
	}
}

func TestProcessTerminationPolicyBlocksUserOwnedSessionInfrastructure(t *testing.T) {
	for _, name := range []string{"systemd-journal", "systemd-resolve", "dbus-broker"} {
		t.Run(name, func(t *testing.T) {
			identity := ProcessIdentity{PID: 4500, PPID: 4000, UID: 1000, Name: name, StartTicks: 123}
			policy := ProcessPolicy{
				CurrentUID: 1000, SelfPID: 5000, AllowedNames: map[string]bool{name: true},
				Lookup: func(context.Context, int) (ProcessIdentity, error) { return identity, nil },
				Terminate: func(context.Context, ProcessIdentity) error {
					t.Fatal("session infrastructure signaled")
					return nil
				},
			}
			request := ProcessRequest{PID: 4500, ExpectedName: name, ExpectedStartTicks: 123, Confirmation: "TERMINATE 4500"}
			if err := policy.Execute(context.Background(), request); err == nil {
				t.Fatal("protected session process accepted")
			}
		})
	}
}

func TestProcessTerminationPolicyFailsClosedOnLookupOrSignalError(t *testing.T) {
	policy := ProcessPolicy{CurrentUID: 1000, SelfPID: 5000, AllowedNames: map[string]bool{"vite": true}, Lookup: func(context.Context, int) (ProcessIdentity, error) {
		return ProcessIdentity{}, errors.New("permission denied")
	}, Terminate: func(context.Context, ProcessIdentity) error { t.Fatal("unexpected signal"); return nil }}
	if err := policy.Execute(context.Background(), ProcessRequest{PID: 4500, ExpectedName: "vite", ExpectedStartTicks: 1, Confirmation: "TERMINATE 4500"}); err == nil {
		t.Fatal("lookup error ignored")
	}
}

func TestProcessTerminationPolicyRejectsPrivilegedCallerAndEmptyAllowlist(t *testing.T) {
	request := ProcessRequest{PID: 4500, ExpectedName: "vite", ExpectedStartTicks: 123, Confirmation: "TERMINATE 4500"}
	for _, policy := range []ProcessPolicy{
		{CurrentUID: 0, SelfPID: 5000, AllowedNames: map[string]bool{"vite": true}},
		{CurrentUID: 1000, SelfPID: 5000, AllowedNames: nil},
	} {
		policy.Lookup = func(context.Context, int) (ProcessIdentity, error) {
			t.Fatal("unexpected lookup")
			return ProcessIdentity{}, nil
		}
		policy.Terminate = func(context.Context, ProcessIdentity) error { t.Fatal("unexpected signal"); return nil }
		if err := policy.Execute(context.Background(), request); err == nil {
			t.Fatal("unsafe caller accepted")
		}
	}
}
