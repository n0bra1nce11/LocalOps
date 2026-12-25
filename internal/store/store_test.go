package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenMigratesAndProtectsDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "localops", "history.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	file, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if file.Mode().Perm() != 0600 {
		t.Fatalf("db mode=%o", file.Mode().Perm())
	}
	dir, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if dir.Mode().Perm() != 0700 {
		t.Fatalf("dir mode=%o", dir.Mode().Perm())
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("reopen migration: %v", err)
	}
	defer s.Close()
}

func TestMetricsHistoryAndRetention(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "localops", "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	old := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	recent := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	cpu := 12.5
	for _, sample := range []MetricSample{{At: old, CPUPercent: nil, MemoryUsedBytes: 100, SwapUsedBytes: 0}, {At: recent, CPUPercent: &cpu, MemoryUsedBytes: 200, SwapUsedBytes: 10}} {
		if err := s.AppendMetric(ctx, sample); err != nil {
			t.Fatal(err)
		}
	}
	items, err := s.History(ctx, old, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].CPUPercent != nil || items[1].CPUPercent == nil || *items[1].CPUPercent != 12.5 {
		t.Fatalf("history=%+v", items)
	}
	if err := s.Prune(ctx, recent); err != nil {
		t.Fatal(err)
	}
	items, err = s.History(ctx, old, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !items[0].At.Equal(recent) {
		t.Fatalf("retained=%+v", items)
	}
}

func TestAuditEventsPersistAndPrune(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "localops", "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	old := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	recent := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	if err := s.RecordEvent(ctx, Event{At: old, Type: "startup", Module: "app", Outcome: "ok"}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordEvent(ctx, Event{At: recent, Type: "module_error", Module: "docker", Outcome: "unavailable"}); err != nil {
		t.Fatal(err)
	}
	events, err := s.Events(ctx, "docker", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Type != "module_error" {
		t.Fatalf("filtered=%+v", events)
	}
	if err := s.Prune(ctx, recent); err != nil {
		t.Fatal(err)
	}
	events, err = s.Events(ctx, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Module != "docker" {
		t.Fatalf("retained=%+v", events)
	}
}

func TestOpenRejectsWorldReadableDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "localops", "history.db")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("not a database"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("unsafe permissions accepted")
	}
}

func TestHistoryLimitReturnsLatestSamplesInTimeOrder(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "localops", "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	base := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		if err := s.AppendMetric(context.Background(), MetricSample{At: base.Add(time.Duration(i) * time.Second), MemoryUsedBytes: uint64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	items, err := s.History(context.Background(), base, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].MemoryUsedBytes != 1 || items[1].MemoryUsedBytes != 2 {
		t.Fatalf("latest=%+v", items)
	}
}

func TestNetworkHistoryBatchMigrationAndRetention(t *testing.T) {
	path := filepath.Join(t.TempDir(), "localops", "history.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	old := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	recent := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	down, up := 12.5, 5.5
	if err := s.AppendNetwork(ctx, []NetworkSample{{At: old, Name: "eth0"}, {At: recent, Name: "eth0", DownloadBytesPerSecond: &down, UploadBytesPerSecond: &up}, {At: recent, Name: "lo"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	items, err := s.NetworkHistory(ctx, "eth0", old, 100)
	if err != nil || len(items) != 2 || items[0].DownloadBytesPerSecond != nil || items[1].DownloadBytesPerSecond == nil || *items[1].DownloadBytesPerSecond != down {
		t.Fatalf("history=%+v err=%v", items, err)
	}
	if err := s.Prune(ctx, recent); err != nil {
		t.Fatal(err)
	}
	items, err = s.NetworkHistory(ctx, "eth0", old, 100)
	if err != nil || len(items) != 1 || !items[0].At.Equal(recent) {
		t.Fatalf("retained=%+v err=%v", items, err)
	}
	if _, err := s.NetworkHistory(ctx, "eth0", old, 10001); err == nil {
		t.Fatal("unbounded limit accepted")
	}
}
