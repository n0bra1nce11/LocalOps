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
	Timestamp            time.Time     `json:"timestamp"`
	Hostname             string        `json:"hostname"`
	OS                   string        `json:"os"`
	Kernel               string        `json:"kernel"`
	UptimeSeconds        float64       `json:"uptime_seconds"`
	CPUPercent           *float64      `json:"cpu_percent"`
	CPUModel             string        `json:"cpu_model"`
	Cores                []Core        `json:"cores"`
	Temperatures         []Temperature `json:"temperatures"`
	Batteries            []Battery     `json:"batteries"`
	GPUs                 []GPU         `json:"gpus"`
	Load1                float64       `json:"load_1"`
	Load5                float64       `json:"load_5"`
	Load15               float64       `json:"load_15"`
	MemoryTotalBytes     uint64        `json:"memory_total_bytes"`
	MemoryAvailableBytes uint64        `json:"memory_available_bytes"`
	MemoryCachedBytes    uint64        `json:"memory_cached_bytes"`
	SwapTotalBytes       uint64        `json:"swap_total_bytes"`
	SwapUsedBytes        uint64        `json:"swap_used_bytes"`
}

type Core struct {
	Index   int      `json:"index"`
	Percent *float64 `json:"percent"`
}

type Temperature struct {
	Label   string  `json:"label"`
	Celsius float64 `json:"celsius"`
}
type Battery struct {
	Name    string `json:"name"`
	Percent int    `json:"percent"`
	Status  string `json:"status"`
}
type GPU struct {
	Name               string   `json:"name"`
	VendorID           string   `json:"vendor_id"`
	DeviceID           string   `json:"device_id"`
	UtilizationPercent *float64 `json:"utilization_percent"`
	MemoryTotalBytes   *uint64  `json:"memory_total_bytes"`
	MemoryUsedBytes    *uint64  `json:"memory_used_bytes"`
}

type cpuTime struct{ total, idle uint64 }

type Collector struct {
	procRoot, etcRoot, sysRoot string
	mu                         sync.Mutex
	lastTotal, lastIdle        uint64
	hasCPU                     bool
	lastCores                  map[int]cpuTime
}

func New(procRoot, etcRoot string) *Collector {
	return &Collector{procRoot: procRoot, etcRoot: etcRoot, sysRoot: filepath.Join(filepath.Dir(procRoot), "sys")}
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
	cores, err := parseCPUCores(data)
	if err != nil {
		return Snapshot{}, err
	}
	s.Cores = make([]Core, 0, len(cores))
	if info, readErr := os.ReadFile(filepath.Join(c.procRoot, "cpuinfo")); readErr == nil {
		s.CPUModel = parseCPUModel(info)
	}
	c.mu.Lock()
	if c.hasCPU && total > c.lastTotal && idle >= c.lastIdle && idle-c.lastIdle <= total-c.lastTotal {
		percent := 100 * float64((total-c.lastTotal)-(idle-c.lastIdle)) / float64(total-c.lastTotal)
		s.CPUPercent = &percent
	}
	c.lastTotal, c.lastIdle, c.hasCPU = total, idle, true
	for _, core := range cores {
		item := Core{Index: core.Index}
		if last, ok := c.lastCores[core.Index]; ok && core.Time.total > last.total && core.Time.idle >= last.idle && core.Time.idle-last.idle <= core.Time.total-last.total {
			percent := 100 * float64((core.Time.total-last.total)-(core.Time.idle-last.idle)) / float64(core.Time.total-last.total)
			item.Percent = &percent
		}
		s.Cores = append(s.Cores, item)
	}
	c.lastCores = make(map[int]cpuTime, len(cores))
	for _, core := range cores {
		c.lastCores[core.Index] = core.Time
	}
	c.mu.Unlock()
	s.Temperatures = readTemperatures(filepath.Join(c.sysRoot, "class/thermal"))
	s.Batteries = readBatteries(filepath.Join(c.sysRoot, "class/power_supply"))
	s.GPUs = readGPUs(filepath.Join(c.sysRoot, "class/drm"))
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

func readTemperatures(root string) []Temperature {
	out := []Temperature{}
	entries, err := os.ReadDir(root)
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if len(out) >= 256 {
			break
		}
		if !strings.HasPrefix(entry.Name(), "thermal_zone") {
			continue
		}
		path := filepath.Join(root, entry.Name())
		value, err := readInt(filepath.Join(path, "temp"))
		if err != nil || value < -50000 || value > 200000 {
			continue
		}
		label := strings.TrimSpace(readText(filepath.Join(path, "type")))
		if label == "" {
			label = entry.Name()
		}
		out = append(out, Temperature{Label: label, Celsius: float64(value) / 1000})
	}
	return out
}

func readBatteries(root string) []Battery {
	out := []Battery{}
	entries, err := os.ReadDir(root)
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if len(out) >= 64 {
			break
		}
		path := filepath.Join(root, entry.Name())
		if strings.TrimSpace(readText(filepath.Join(path, "type"))) != "Battery" {
			continue
		}
		capacity, err := readInt(filepath.Join(path, "capacity"))
		if err != nil || capacity < 0 || capacity > 100 {
			continue
		}
		status := strings.TrimSpace(readText(filepath.Join(path, "status")))
		if status == "" {
			status = "unknown"
		}
		out = append(out, Battery{Name: entry.Name(), Percent: int(capacity), Status: status})
	}
	return out
}

func readGPUs(root string) []GPU {
	out := []GPU{}
	entries, err := os.ReadDir(root)
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if len(out) >= 64 {
			break
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "card") || strings.Contains(name, "-") {
			continue
		}
		path := filepath.Join(root, name, "device")
		vendor := strings.TrimSpace(readText(filepath.Join(path, "vendor")))
		device := strings.TrimSpace(readText(filepath.Join(path, "device")))
		if vendor == "" || device == "" {
			continue
		}
		gpu := GPU{Name: name, VendorID: vendor, DeviceID: device}
		if busy, err := readUint(filepath.Join(path, "gpu_busy_percent")); err == nil && busy <= 100 {
			value := float64(busy)
			gpu.UtilizationPercent = &value
		}
		if total, err := readUint(filepath.Join(path, "mem_info_vram_total")); err == nil {
			gpu.MemoryTotalBytes = &total
		}
		if used, err := readUint(filepath.Join(path, "mem_info_vram_used")); err == nil && (gpu.MemoryTotalBytes == nil || used <= *gpu.MemoryTotalBytes) {
			gpu.MemoryUsedBytes = &used
		}
		out = append(out, gpu)
	}
	return out
}

func readText(path string) string {
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 4096 {
		return ""
	}
	return string(data)
}

func readInt(path string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(readText(path)), 10, 64)
}

func readUint(path string) (uint64, error) {
	return strconv.ParseUint(strings.TrimSpace(readText(path)), 10, 64)
}

type indexedTime struct {
	Index int
	Time  cpuTime
}

func parseCPUCores(data []byte) ([]indexedTime, error) {
	var cores []indexedTime
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if !strings.HasPrefix(fields[0], "cpu") || fields[0] == "cpu" {
			continue
		}
		index, err := strconv.Atoi(strings.TrimPrefix(fields[0], "cpu"))
		if err != nil || index < 0 {
			continue
		}
		total, idle, err := parseCPUTimes(fields)
		if err != nil {
			return nil, err
		}
		cores = append(cores, indexedTime{Index: index, Time: cpuTime{total: total, idle: idle}})
	}
	return cores, nil
}

func parseCPUModel(data []byte) string {
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && (strings.TrimSpace(key) == "model name" || strings.TrimSpace(key) == "Hardware") {
			return strings.TrimSpace(value)
		}
	}
	return ""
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
	return parseCPUTimes(fields)
}

func parseCPUTimes(fields []string) (total, idle uint64, err error) {
	if len(fields) < 5 {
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
		if ^uint64(0)-idle < iowait {
			return 0, 0, errors.New("invalid CPU iowait")
		}
		idle += iowait
	}
	return total, idle, nil
}
