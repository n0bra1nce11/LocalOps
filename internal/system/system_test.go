package system

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func writeFixture(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotReadsProcfsAndDistinguishesUnavailableCPU(t *testing.T) {
	root := t.TempDir()
	proc := filepath.Join(root, "proc")
	etc := filepath.Join(root, "etc")
	writeFixture(t, proc, "meminfo", "MemTotal: 1024 kB\nMemAvailable: 256 kB\nCached: 128 kB\nSwapTotal: 512 kB\nSwapFree: 384 kB\n")
	writeFixture(t, proc, "uptime", "123.50 12.00\n")
	writeFixture(t, proc, "loadavg", "0.10 0.20 0.30 1/100 123\n")
	writeFixture(t, proc, "sys/kernel/osrelease", "6.1.0-test\n")
	writeFixture(t, proc, "stat", "cpu  100 0 100 800 0 0 0 0 0 0\ncpu0 100 0 100 800 0 0 0 0 0 0\n")
	writeFixture(t, etc, "os-release", "NAME=Kali GNU/Linux\nPRETTY_NAME=Kali GNU/Linux Rolling\n")
	c := New(proc, etc)
	s, err := c.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.OS != "Kali GNU/Linux Rolling" || s.Kernel != "6.1.0-test" || s.UptimeSeconds != 123.5 {
		t.Fatalf("identity = %+v", s)
	}
	if s.MemoryTotalBytes != 1048576 || s.MemoryAvailableBytes != 262144 || s.MemoryCachedBytes != 131072 {
		t.Fatalf("memory = %+v", s)
	}
	if s.SwapTotalBytes != 524288 || s.SwapUsedBytes != 131072 {
		t.Fatalf("swap = %+v", s)
	}
	if s.Load1 != 0.1 || s.Load5 != 0.2 || s.Load15 != 0.3 {
		t.Fatalf("load = %+v", s)
	}
	if s.CPUPercent != nil {
		t.Fatal("first CPU sample should be unavailable")
	}
	writeFixture(t, proc, "stat", "cpu  200 0 200 1000 0 0 0 0 0 0\ncpu0 200 0 200 1000 0 0 0 0 0 0\n")
	s, err = c.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.CPUPercent == nil || *s.CPUPercent < 49.9 || *s.CPUPercent > 50.1 {
		t.Fatalf("CPU = %v", s.CPUPercent)
	}
}

func TestSnapshotRejectsMalformedRequiredMetrics(t *testing.T) {
	root := t.TempDir()
	proc := filepath.Join(root, "proc")
	writeFixture(t, proc, "meminfo", "MemTotal: nope kB\n")
	if _, err := New(proc, filepath.Join(root, "etc")).Snapshot(context.Background()); err == nil {
		t.Fatal("malformed metrics accepted")
	}
}
