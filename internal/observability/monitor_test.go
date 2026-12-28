package observability

import (
	"context"
	"errors"
	"testing"

	"localops/internal/ports"
)

func TestPortMonitorPreservesCandidateOnReadFailureAndDoesNotDuplicateEvent(t *testing.T) {
	detector := &PortDetector{}
	detector.SetBaseline(nil)
	socket := ports.Socket{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 3000, State: "LISTEN", Binding: "non_loopback"}
	calls, recorded := 0, 0
	monitor := PortMonitor{
		Detector: detector,
		Collect: func(context.Context) ([]ports.Socket, error) {
			calls++
			if calls == 2 {
				return nil, errors.New("procfs unavailable")
			}
			return []ports.Socket{socket}, nil
		},
		Record: func(context.Context, PortBinding) error { recorded++; return nil },
	}
	if err := monitor.Tick(context.Background()); err != nil || recorded != 0 {
		t.Fatalf("first tick: recorded=%d err=%v", recorded, err)
	}
	if err := monitor.Tick(context.Background()); err == nil || recorded != 0 {
		t.Fatalf("failed collection: recorded=%d err=%v", recorded, err)
	}
	if err := monitor.Tick(context.Background()); err != nil || recorded != 1 {
		t.Fatalf("second successful observation: recorded=%d err=%v", recorded, err)
	}
	if err := monitor.Tick(context.Background()); err != nil || recorded != 1 {
		t.Fatalf("duplicate tick: recorded=%d err=%v", recorded, err)
	}
	view := detector.View()
	if !view.Configured || len(view.New) != 1 || view.New[0].Port != 3000 {
		t.Fatalf("view = %+v", view)
	}
}

func TestPortMonitorRetriesFailedEventWrite(t *testing.T) {
	detector := &PortDetector{}
	detector.SetBaseline(nil)
	socket := ports.Socket{Protocol: "tcp", Family: "ipv4", Address: "127.0.0.1", Port: 3000, State: "LISTEN", Binding: "loopback"}
	writes := 0
	monitor := PortMonitor{
		Detector: detector,
		Collect:  func(context.Context) ([]ports.Socket, error) { return []ports.Socket{socket}, nil },
		Record: func(context.Context, PortBinding) error {
			writes++
			if writes == 1 {
				return errors.New("database unavailable")
			}
			return nil
		},
	}
	_ = monitor.Tick(context.Background())
	if err := monitor.Tick(context.Background()); err == nil {
		t.Fatal("failed event write was hidden")
	}
	if err := monitor.Tick(context.Background()); err != nil || writes != 2 {
		t.Fatalf("event not retried: writes=%d err=%v", writes, err)
	}
}

func TestPortControllerKeepsApprovedBaselineWhenSaveFails(t *testing.T) {
	previous := PortBinding{Protocol: "tcp", Family: "ipv4", Address: "127.0.0.1", Port: 9876, Binding: "loopback"}
	detector := &PortDetector{}
	detector.SetBaseline([]PortBinding{previous})
	controller := PortController{
		Detector: detector,
		Collect: func(context.Context) ([]ports.Socket, error) {
			return []ports.Socket{{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 3000, State: "LISTEN"}}, nil
		},
		Save: func(context.Context, []PortBinding) error { return errors.New("database unavailable") },
	}
	if _, err := controller.SaveBaseline(context.Background()); err == nil {
		t.Fatal("failed save returned success")
	}
	view := controller.View()
	if !view.Configured || len(view.Bindings) != 1 || view.Bindings[0] != previous {
		t.Fatalf("previous baseline replaced: %+v", view)
	}
}
