package management

import (
	"context"
	"errors"
	"testing"
)

func TestPidfdAdapterRechecksIdentityAfterOpeningHandle(t *testing.T) {
	initial := ProcessIdentity{PID: 4500, PPID: 4000, UID: 1000, Name: "vite", StartTicks: 123}
	current := initial
	opened, sent, closed := 0, 0, 0
	adapter := ProcessAdapter{
		Open:  func(int) (int, error) { opened++; return 42, nil },
		Read:  func(context.Context, int) (ProcessIdentity, error) { return current, nil },
		Send:  func(int) error { sent++; return nil },
		Close: func(int) error { closed++; return nil },
	}
	current.StartTicks++
	if err := adapter.Terminate(context.Background(), initial); err == nil {
		t.Fatal("changed identity accepted")
	}
	if opened != 1 || sent != 0 || closed != 1 {
		t.Fatalf("calls open=%d send=%d close=%d", opened, sent, closed)
	}
	current = initial
	if err := adapter.Terminate(context.Background(), initial); err != nil {
		t.Fatal(err)
	}
	if sent != 1 || closed != 2 {
		t.Fatalf("calls send=%d close=%d", sent, closed)
	}
}

func TestPidfdAdapterFailsClosedWhenOpenOrReadFails(t *testing.T) {
	initial := ProcessIdentity{PID: 4500, PPID: 4000, UID: 1000, Name: "vite", StartTicks: 123}
	adapter := ProcessAdapter{Open: func(int) (int, error) { return 0, errors.New("pidfd unsupported") }, Send: func(int) error { t.Fatal("signal after open error"); return nil }}
	if err := adapter.Terminate(context.Background(), initial); err == nil {
		t.Fatal("open error ignored")
	}
}
