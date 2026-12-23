package system

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Snapshot struct {
	Timestamp            time.Time `json:"timestamp"`
	Hostname             string    `json:"hostname"`
	OS                   string    `json:"os"`
	Kernel               string    `json:"kernel"`
	UptimeSeconds        float64   `json:"uptime_seconds"`
	CPUPercent           *float64  `json:"cpu_percent"`
	Load1                float64   `json:"load_1"`
	Load5                float64   `json:"load_5"`
	Load15               float64   `json:"load_15"`
	MemoryTotalBytes     uint64    `json:"memory_total_bytes"`
	MemoryAvailableBytes uint64    `json:"memory_available_bytes"`
	MemoryCachedBytes    uint64    `json:"memory_cached_bytes"`
	SwapTotalBytes       uint64    `json:"swap_total_bytes"`
	SwapUsedBytes        uint64    `json:"swap_used_bytes"`
}

type Collector struct {
	procRoot, etcRoot   string
	mu                  sync.Mutex
	lastTotal, lastIdle uint64
	hasCPU              bool
}

func New(procRoot, etcRoot string) *Collector {
	return &Collector{procRoot: procRoot, etcRoot: etcRoot}
}

func (c *Collector) Snapshot(ctx context.Context) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	var s Snapshot
	s.Timestamp = time.Now().UTC()
	var err error
	s.Hostname, err = os.Hostname()
	if err != nil {
		return Snapshot{}, err
	}
	if data, readErr := os.ReadFile(filepath.Join(c.etcRoot, "os-release")); readErr == nil {
		s.OS = parseOS(data)
	}
	if s.OS == "" {
		s.OS = "Linux"
	}
	data, err := os.ReadFile(filepath.Join(c.procRoot, "sys/kernel/osrelease"))
	if err != nil {
		return Snapshot{}, err
	}
	s.Kernel = strings.TrimSpace(string(data))
	data, err = os.ReadFile(filepath.Join(c.procRoot, "uptime"))
	if err != nil {
		return Snapshot{}, err
	}
	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return Snapshot{}, errors.New("invalid uptime")
	}
	s.UptimeSeconds, err = strconv.ParseFloat(fields[0], 64)
	if err != nil || s.UptimeSeconds < 0 {
		return Snapshot{}, errors.New("invalid uptime")
	}
	data, err = os.ReadFile(filepath.Join(c.procRoot, "loadavg"))
	if err != nil {
		return Snapshot{}, err
	}
	fields = strings.Fields(string(data))
	if len(fields) < 3 {
		return Snapshot{}, errors.New("invalid load averages")
	}
	loads := []*float64{&s.Load1, &s.Load5, &s.Load15}
	for i := range loads {
		*loads[i], err = strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return Snapshot{}, errors.New("invalid load averages")
		}
	}
	data, err = os.ReadFile(filepath.Join(c.procRoot, "meminfo"))
	if err != nil {
		return Snapshot{}, err
	}
	mem, err := parseMeminfo(data)
	if err != nil {
		return Snapshot{}, err
	}
	s.MemoryTotalBytes, s.MemoryAvailableBytes, s.MemoryCachedBytes = mem["MemTotal"], mem["MemAvailable"], mem["Cached"]
	s.SwapTotalBytes = mem["SwapTotal"]
	if mem["SwapFree"] > s.SwapTotalBytes {
		return Snapshot{}, errors.New("swap free exceeds total")
	}
	s.SwapUsedBytes = s.SwapTotalBytes - mem["SwapFree"]
	if s.MemoryAvailableBytes > s.MemoryTotalBytes {
		return Snapshot{}, errors.New("available memory exceeds total")
	}
	data, err = os.ReadFile(filepath.Join(c.procRoot, "stat"))
	if err != nil {
		return Snapshot{}, err
	}
	total, idle, err := parseCPU(data)
	if err != nil {
		return Snapshot{}, err
	}
	c.mu.Lock()
	if c.hasCPU && total > c.lastTotal && idle >= c.lastIdle && idle-c.lastIdle <= total-c.lastTotal {
		percent := 100 * float64((total-c.lastTotal)-(idle-c.lastIdle)) / float64(total-c.lastTotal)
		s.CPUPercent = &percent
	}
	c.lastTotal, c.lastIdle, c.hasCPU = total, idle, true
	c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

func parseOS(data []byte) string {
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
		}
	}
	return ""
}

func parseMeminfo(data []byte) (map[string]uint64, error) {
	needed := map[string]bool{"MemTotal": true, "MemAvailable": true, "Cached": true, "SwapTotal": true, "SwapFree": true}
	values := make(map[string]uint64, len(needed))
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		if !needed[key] {
			continue
		}
		if len(fields) != 3 || fields[2] != "kB" {
			return nil, fmt.Errorf("invalid %s", key)
		}
		v, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil || v > ^uint64(0)/1024 {
			return nil, fmt.Errorf("invalid %s", key)
		}
		values[key] = v * 1024
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	for key := range needed {
		if _, ok := values[key]; !ok {
			return nil, fmt.Errorf("missing %s", key)
		}
	}
	return values, nil
}

func parseCPU(data []byte) (total, idle uint64, err error) {
	line := strings.SplitN(string(data), "\n", 2)[0]
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0, errors.New("invalid CPU times")
	}
	for _, field := range fields[1:] {
		v, parseErr := strconv.ParseUint(field, 10, 64)
		if parseErr != nil || ^uint64(0)-total < v {
			return 0, 0, errors.New("invalid CPU times")
		}
		total += v
	}
	idle, err = strconv.ParseUint(fields[4], 10, 64)
	if err != nil {
		return 0, 0, errors.New("invalid CPU idle")
	}
	if len(fields) > 5 {
		iowait, parseErr := strconv.ParseUint(fields[5], 10, 64)
		if parseErr != nil {
			return 0, 0, errors.New("invalid CPU iowait")
		}
		idle += iowait
	}
	return total, idle, nil
}
