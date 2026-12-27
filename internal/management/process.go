package management

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

type ProcessIdentity struct {
	PID        int
	PPID       int
	UID        int
	Name       string
	StartTicks uint64
}

type ProcessRequest struct {
	PID                int    `json:"pid"`
	ExpectedName       string `json:"expected_name"`
	ExpectedStartTicks uint64 `json:"expected_start_ticks"`
	Confirmation       string `json:"confirmation"`
}

// ProcessPolicy authorizes one narrow operation. The Terminate adapter must
// independently bind the signal to this identity (for example through pidfd).
type ProcessPolicy struct {
	CurrentUID   int
	SelfPID      int
	AllowedNames map[string]bool
	Lookup       func(context.Context, int) (ProcessIdentity, error)
	Terminate    func(context.Context, ProcessIdentity) error
}

var protectedNames = map[string]bool{
	"systemd": true, "init": true, "sshd": true, "dbus-daemon": true,
	"NetworkManager": true, "dockerd": true, "containerd": true, "localops": true,
	"dbus-broker": true,
}

// ProtectedProcessName identifies process names that must never be terminated
// through LocalOps, including names truncated by procfs comm.
func ProtectedProcessName(name string) bool {
	// procfs comm truncates names at 15 bytes, so cover the entire systemd
	// family rather than enumerating each potentially truncated daemon name.
	return protectedNames[name] || strings.HasPrefix(name, "systemd-")
}

func (p ProcessPolicy) Execute(ctx context.Context, request ProcessRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.CurrentUID <= 0 || request.PID <= 2 || request.PID == p.SelfPID || request.ExpectedStartTicks == 0 || request.ExpectedName == "" || len(request.ExpectedName) > 128 || request.Confirmation != "TERMINATE "+strconv.Itoa(request.PID) {
		return errors.New("process termination denied")
	}
	if p.Lookup == nil || p.Terminate == nil || !p.AllowedNames[request.ExpectedName] || ProtectedProcessName(request.ExpectedName) {
		return errors.New("process termination denied")
	}
	identity, err := p.Lookup(ctx, request.PID)
	if err != nil {
		return err
	}
	if identity.PID != request.PID || identity.PID <= 2 || identity.PID == p.SelfPID || identity.PPID <= 0 || identity.UID != p.CurrentUID || identity.Name != request.ExpectedName || identity.StartTicks != request.ExpectedStartTicks || ProtectedProcessName(identity.Name) {
		return errors.New("process identity mismatch or protected target")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return p.Terminate(ctx, identity)
}
