package observability

import (
	"context"
	"errors"
	"localops/internal/docker"
	"localops/internal/services"
	"testing"
	"time"
)

func TestChangeMonitorRetriesFailedBatch(t *testing.T) {
	calls := 0
	m := &ChangeMonitor{Observer: &ChangeObserver{}, Record: func(context.Context, time.Time, []Change) error {
		calls++
		if calls == 1 {
			return errors.New("db")
		}
		return nil
	}}
	baseline := services.Snapshot{System: services.Scope{Status: "available", Services: []services.Service{{Name: "demo.service", ActiveState: "active"}}}}
	if err := m.Tick(context.Background(), baseline, docker.Snapshot{}, nil); err != nil {
		t.Fatal(err)
	}
	baseline.System.Services[0].ActiveState = "failed"
	if err := m.Tick(context.Background(), baseline, docker.Snapshot{}, nil); err == nil {
		t.Fatal("write failed")
	}
	if err := m.Tick(context.Background(), baseline, docker.Snapshot{}, nil); err != nil || calls != 2 {
		t.Fatalf("retry %d %v", calls, err)
	}
}
