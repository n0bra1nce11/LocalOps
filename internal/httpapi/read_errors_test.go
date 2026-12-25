package httpapi

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"localops/internal/store"
)

func TestReadErrorReporterCoalescesConcurrentRequests(t *testing.T) {
	var writes atomic.Int32
	reporter := newReadErrorReporter(func(context.Context, store.Event) error {
		writes.Add(1)
		return nil
	}, time.Now)
	var group sync.WaitGroup
	for range 32 {
		group.Add(1)
		go func() {
			defer group.Done()
			reporter.Record(context.Background(), "docker")
		}()
	}
	group.Wait()
	if writes.Load() != 1 {
		t.Fatalf("concurrent duplicate audit writes: %d", writes.Load())
	}
}

func TestReadErrorReporterRetriesAfterAuditFailure(t *testing.T) {
	var calls int
	reporter := newReadErrorReporter(func(context.Context, store.Event) error {
		calls++
		if calls == 1 {
			return errors.New("temporary storage failure")
		}
		return nil
	}, time.Now)
	reporter.Record(context.Background(), "docker")
	reporter.Record(context.Background(), "docker")
	if calls != 2 {
		t.Fatalf("audit failure was not retried: %d calls", calls)
	}
}

func TestReadErrorReporterPersistsThroughStore(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(stateDir, 0700); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(stateDir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	reporter := newReadErrorReporter(db.RecordEvent, time.Now)
	reporter.Record(context.Background(), "docker")
	events, err := db.Events(context.Background(), "docker", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Type != "read_error" || events[0].Outcome != "failed" || events[0].Target != "" {
		t.Fatalf("persisted read errors = %+v", events)
	}
}
