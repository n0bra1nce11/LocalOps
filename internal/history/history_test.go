package history

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"localops/internal/store"
	"localops/internal/system"
)

type fixtureSampler struct {
	snapshot system.Snapshot
	err      error
}

func (f fixtureSampler) Snapshot(context.Context) (system.Snapshot, error) { return f.snapshot, f.err }

func TestRecordPersistsActualSystemSample(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "localops", "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	at := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	cpu := 12.5
	sample := system.Snapshot{Timestamp: at, CPUPercent: &cpu, MemoryTotalBytes: 1000, MemoryAvailableBytes: 400, SwapUsedBytes: 50}
	if err := Record(context.Background(), fixtureSampler{snapshot: sample}, s); err != nil {
		t.Fatal(err)
	}
	items, err := s.History(context.Background(), at, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].MemoryUsedBytes != 600 || items[0].SwapUsedBytes != 50 || items[0].CPUPercent == nil || *items[0].CPUPercent != 12.5 {
		t.Fatalf("history=%+v", items)
	}
}

func TestRecordDoesNotWriteFailedCollection(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "localops", "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := Record(context.Background(), fixtureSampler{err: errors.New("proc unavailable")}, s); err == nil {
		t.Fatal("collection error ignored")
	}
	items, err := s.History(context.Background(), time.Unix(0, 0), 10)
	if err != nil || len(items) != 0 {
		t.Fatalf("history=%+v err=%v", items, err)
	}
}
