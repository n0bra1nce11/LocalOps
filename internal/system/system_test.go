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

func TestSnapshotReportsPerCoreCPUAndModel(t *testing.T) {
	root := t.TempDir()
	proc, etc := filepath.Join(root, "proc"), filepath.Join(root, "etc")
	writeFixture(t, proc, "meminfo", "MemTotal: 1024 kB\nMemAvailable: 256 kB\nCached: 128 kB\nSwapTotal: 512 kB\nSwapFree: 384 kB\n")
	writeFixture(t, proc, "uptime", "123 0\n")
	writeFixture(t, proc, "loadavg", "0.1 0.2 0.3 1/10 1\n")
	writeFixture(t, proc, "sys/kernel/osrelease", "test\n")
	writeFixture(t, proc, "cpuinfo", "processor : 0\nmodel name : Fixture CPU\n")
	writeFixture(t, proc, "stat", "cpu 100 0 100 800 0 0 0 0\ncpu0 50 0 50 400 0 0 0 0\ncpu1 50 0 50 400 0 0 0 0\n")
	c := New(proc, etc)
	first, err := c.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if first.CPUModel != "Fixture CPU" || len(first.Cores) != 2 || first.Cores[0].Percent != nil {
		t.Fatalf("first = %+v", first)
	}
	writeFixture(t, proc, "stat", "cpu 150 0 150 900 0 0 0 0\ncpu0 100 0 100 400 0 0 0 0\ncpu1 50 0 50 500 0 0 0 0\n")
	second, err := c.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if second.Cores[0].Percent == nil || *second.Cores[0].Percent != 100 || second.Cores[1].Percent == nil || *second.Cores[1].Percent != 0 {
		t.Fatalf("second = %+v", second.Cores)
	}
}

func TestSnapshotOptionalSysfsHardware(t *testing.T) {
	root := t.TempDir()
	proc, etc, sys := filepath.Join(root, "proc"), filepath.Join(root, "etc"), filepath.Join(root, "sys")
	writeFixture(t, proc, "meminfo", "MemTotal: 1024 kB\nMemAvailable: 256 kB\nCached: 128 kB\nSwapTotal: 512 kB\nSwapFree: 384 kB\n")
	writeFixture(t, proc, "uptime", "123 0\n")
	writeFixture(t, proc, "loadavg", "0.1 0.2 0.3 1/10 1\n")
	writeFixture(t, proc, "sys/kernel/osrelease", "test\n")
	writeFixture(t, proc, "stat", "cpu 100 0 100 800 0 0 0 0\n")
	writeFixture(t, sys, "class/thermal/thermal_zone0/type", "x86_pkg_temp\n")
	writeFixture(t, sys, "class/thermal/thermal_zone0/temp", "45000\n")
	writeFixture(t, sys, "class/thermal/thermal_zone1/temp", "not-a-number\n")
	writeFixture(t, sys, "class/power_supply/BAT0/type", "Battery\n")
	writeFixture(t, sys, "class/power_supply/BAT0/capacity", "76\n")
	writeFixture(t, sys, "class/power_supply/BAT0/status", "Charging\n")
	writeFixture(t, sys, "class/drm/card0/device/vendor", "0x10de\n")
	writeFixture(t, sys, "class/drm/card0/device/device", "0x1f06\n")
	writeFixture(t, sys, "class/drm/card1/device/vendor", "0x1002\n")
	writeFixture(t, sys, "class/drm/card1/device/device", "0x744c\n")
	writeFixture(t, sys, "class/drm/card1/device/gpu_busy_percent", "0\n")
	writeFixture(t, sys, "class/drm/card1/device/mem_info_vram_total", "8589934592\n")
	writeFixture(t, sys, "class/drm/card1/device/mem_info_vram_used", "1073741824\n")
	s, err := New(proc, etc).Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Temperatures) != 1 || s.Temperatures[0].Celsius != 45 || s.Temperatures[0].Label != "x86_pkg_temp" {
		t.Fatalf("temperatures = %+v", s.Temperatures)
	}
	if len(s.Batteries) != 1 || s.Batteries[0].Percent != 76 || s.Batteries[0].Status != "Charging" {
		t.Fatalf("batteries = %+v", s.Batteries)
	}
	if len(s.GPUs) != 2 || s.GPUs[0].VendorID != "0x10de" || s.GPUs[0].DeviceID != "0x1f06" {
		t.Fatalf("GPUs = %+v", s.GPUs)
	}
	if s.GPUs[0].UtilizationPercent != nil || s.GPUs[0].MemoryTotalBytes != nil || s.GPUs[0].MemoryUsedBytes != nil {
		t.Fatalf("unsupported NVIDIA fixture metrics should be unavailable: %+v", s.GPUs[0])
	}
	if s.GPUs[1].UtilizationPercent == nil || *s.GPUs[1].UtilizationPercent != 0 || s.GPUs[1].MemoryTotalBytes == nil || *s.GPUs[1].MemoryTotalBytes != 8589934592 || s.GPUs[1].MemoryUsedBytes == nil || *s.GPUs[1].MemoryUsedBytes != 1073741824 {
		t.Fatalf("AMD fixture metrics = %+v", s.GPUs[1])
	}
}

func TestGPURejectsInvalidOptionalCounters(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "card0/device/vendor", "0x1002\n")
	writeFixture(t, root, "card0/device/device", "0x744c\n")
	writeFixture(t, root, "card0/device/gpu_busy_percent", "101\n")
	writeFixture(t, root, "card0/device/mem_info_vram_total", "100\n")
	writeFixture(t, root, "card0/device/mem_info_vram_used", "101\n")
	gpus := readGPUs(root)
	if len(gpus) != 1 || gpus[0].UtilizationPercent != nil || gpus[0].MemoryTotalBytes == nil || gpus[0].MemoryUsedBytes != nil {
		t.Fatalf("invalid optional counters accepted: %+v", gpus)
	}
}
