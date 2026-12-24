package processes

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestListParsesProcessWithSpacesAndResourceValues(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "stat"), []byte("cpu 1 2 3 4\nbtime 1000000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "meminfo"), []byte("MemTotal: 102400 kB\n"), 0600); err != nil {
		t.Fatal(err)
	}
	pidDir := filepath.Join(root, "42")
	if err := os.Mkdir(pidDir, 0700); err != nil {
		t.Fatal(err)
	}
	stat := "42 (my dev server) S 1 0 0 0 0 0 0 0 0 0 100 50 0 0 0 0 1 0 300 0 0\n"
	if err := os.WriteFile(filepath.Join(pidDir, "stat"), []byte(stat), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pidDir, "status"), []byte("Name:\tmy dev server\nUid:\t1000\t1000\t1000\t1000\nVmRSS:\t1024 kB\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c := New(root, 100)
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }
	items, err := c.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("count = %d", len(items))
	}
	p := items[0]
	if p.PID != 42 || p.PPID != 1 || p.Name != "my dev server" || p.State != "sleeping" || p.UID != 1000 {
		t.Fatalf("identity = %+v", p)
	}
	if p.MemoryBytes != 1048576 || p.MemoryPercent < 0.99 || p.MemoryPercent > 1.01 {
		t.Fatalf("memory = %+v", p)
	}
	if !p.StartTime.Equal(time.Unix(1000003, 0).UTC()) {
		t.Fatalf("start = %v", p.StartTime)
	}
	if p.StartTicks != 300 {
		t.Fatalf("start ticks = %d", p.StartTicks)
	}
	identity, err := ReadIdentity(context.Background(), root, 42)
	if err != nil {
		t.Fatal(err)
	}
	if identity.PID != 42 || identity.PPID != 1 || identity.UID != 1000 || identity.Name != "my dev server" || identity.StartTicks != 300 {
		t.Fatalf("identity = %+v", identity)
	}
	if p.CPUPercent != nil {
		t.Fatal("first CPU sample should be unavailable")
	}
	now = now.Add(time.Second)
	stat = "42 (my dev server) S 1 0 0 0 0 0 0 0 0 0 110 50 0 0 0 0 1 0 300 0 0\n"
	if err := os.WriteFile(filepath.Join(pidDir, "stat"), []byte(stat), 0600); err != nil {
		t.Fatal(err)
	}
	items, err = c.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if items[0].CPUPercent == nil || *items[0].CPUPercent < 9.9 || *items[0].CPUPercent > 10.1 {
		t.Fatalf("CPU = %v", items[0].CPUPercent)
	}
}

func TestListSkipsVanishedProcesses(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "stat"), []byte("btime 1000000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "meminfo"), []byte("MemTotal: 102400 kB\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "9"), 0700); err != nil {
		t.Fatal(err)
	}
	items, err := New(root, 100).List(context.Background())
	if err != nil || len(items) != 0 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
}

func TestStartTimeHandlesLargeTickCounts(t *testing.T) {
	if got := startTime(1000000, 1_000_000_000, 100); !got.Equal(time.Unix(11000000, 0).UTC()) {
		t.Fatalf("start = %v", got)
	}
}
