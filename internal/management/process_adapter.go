package management

import (
	"context"
	"errors"

	"golang.org/x/sys/unix"
	"localops/internal/processes"
)

// ProcessAdapter binds SIGTERM to a pidfd and rechecks procfs identity after
// opening it. Unsupported kernels or denied permissions fail closed.
type ProcessAdapter struct {
	Open  func(int) (int, error)
	Read  func(context.Context, int) (ProcessIdentity, error)
	Send  func(int) error
	Close func(int) error
}

func NewProcessAdapter() ProcessAdapter {
	return ProcessAdapter{
		Open: func(pid int) (int, error) { return unix.PidfdOpen(pid, 0) },
		Read: func(ctx context.Context, pid int) (ProcessIdentity, error) {
			item, err := processes.ReadIdentity(ctx, "/proc", pid)
			if err != nil {
				return ProcessIdentity{}, err
			}
			return ProcessIdentity{PID: item.PID, PPID: item.PPID, UID: item.UID, Name: item.Name, StartTicks: item.StartTicks}, nil
		},
		Send:  func(fd int) error { return unix.PidfdSendSignal(fd, unix.SIGTERM, nil, 0) },
		Close: unix.Close,
	}
}

func (a ProcessAdapter) Terminate(ctx context.Context, expected ProcessIdentity) error {
	if expected.PID <= 2 || expected.StartTicks == 0 || a.Open == nil || a.Read == nil || a.Send == nil || a.Close == nil {
		return errors.New("process termination denied")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	fd, err := a.Open(expected.PID)
	if err != nil {
		return err
	}
	defer a.Close(fd)
	current, err := a.Read(ctx, expected.PID)
	if err != nil {
		return err
	}
	if current != expected {
		return errors.New("process identity changed")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return a.Send(fd)
}
