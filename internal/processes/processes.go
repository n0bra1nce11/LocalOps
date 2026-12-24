package processes

import (
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Process struct {
	PID           int       `json:"pid"`
	PPID          int       `json:"ppid"`
	Name          string    `json:"name"`
	UID           int       `json:"uid"`
	Owner         string    `json:"owner"`
	State         string    `json:"state"`
	StartTime     time.Time `json:"start_time"`
	StartTicks    uint64    `json:"start_ticks"`
	CPUPercent    *float64  `json:"cpu_percent"`
	MemoryBytes   uint64    `json:"memory_bytes"`
	MemoryPercent float64   `json:"memory_percent"`
}

type reading struct {
	start, cpu uint64
	at         time.Time
}

type Identity struct {
	PID        int
	PPID       int
	UID        int
	Name       string
	StartTicks uint64
}

func ReadIdentity(ctx context.Context, procRoot string, pid int) (Identity, error) {
	if pid < 1 {
		return Identity{}, errors.New("invalid PID")
	}
	if err := ctx.Err(); err != nil {
		return Identity{}, err
	}
	path := filepath.Join(procRoot, strconv.Itoa(pid))
	stat, err := os.ReadFile(filepath.Join(path, "stat"))
	if err != nil {
		return Identity{}, err
	}
	status, err := os.ReadFile(filepath.Join(path, "status"))
	if err != nil {
		return Identity{}, err
	}
	if err := ctx.Err(); err != nil {
		return Identity{}, err
	}
	open := strings.IndexByte(string(stat), '(')
	if open < 0 || strings.TrimSpace(string(stat[:open])) != strconv.Itoa(pid) {
		return Identity{}, errors.New("PID identity mismatch")
	}
	name, _, ppid, _, start, err := parseStat(stat)
	if err != nil {
		return Identity{}, err
	}
	uid, _, err := parseStatus(status)
	if err != nil {
		return Identity{}, err
	}
	return Identity{PID: pid, PPID: ppid, UID: uid, Name: name, StartTicks: start}, nil
}

type Collector struct {
	root     string
	ticks    uint64
	now      func() time.Time
	mu       sync.Mutex
	previous map[int]reading
}

func New(procRoot string, clockTicks uint64) *Collector {
	return &Collector{root: procRoot, ticks: clockTicks, now: time.Now, previous: make(map[int]reading)}
}

func ClockTicks() (uint64, error) {
	data, err := os.ReadFile("/proc/self/auxv")
	if err != nil {
		return 0, err
	}
	word := strconv.IntSize / 8
	for i := 0; i+2*word <= len(data); i += 2 * word {
		var key, value uint64
		if word == 8 {
			key = binary.NativeEndian.Uint64(data[i:])
			value = binary.NativeEndian.Uint64(data[i+word:])
		} else {
			key = uint64(binary.NativeEndian.Uint32(data[i:]))
			value = uint64(binary.NativeEndian.Uint32(data[i+word:]))
		}
		if key == 17 && value > 0 {
			return value, nil
		}
	}
	return 0, errors.New("clock ticks unavailable")
}

func (c *Collector) List(ctx context.Context) ([]Process, error) {
	if c.ticks == 0 {
		return nil, errors.New("clock ticks unavailable")
	}
	boot, err := readBootTime(filepath.Join(c.root, "stat"))
	if err != nil {
		return nil, err
	}
	memTotal, err := readMemTotal(filepath.Join(c.root, "meminfo"))
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(c.root)
	if err != nil {
		return nil, err
	}
	owners := readOwners("/etc/passwd")
	now := c.now()
	items := make([]Process, 0, len(entries))
	current := make(map[int]reading)
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid < 1 || !entry.IsDir() {
			continue
		}
		statData, err := os.ReadFile(filepath.Join(c.root, entry.Name(), "stat"))
		if err != nil {
			continue
		}
		statusData, err := os.ReadFile(filepath.Join(c.root, entry.Name(), "status"))
		if err != nil {
			continue
		}
		name, state, ppid, cpu, start, err := parseStat(statData)
		if err != nil {
			continue
		}
		uid, rss, err := parseStatus(statusData)
		if err != nil {
			continue
		}
		owner := owners[uid]
		if owner == "" {
			owner = strconv.Itoa(uid)
		}
		p := Process{PID: pid, PPID: ppid, Name: name, UID: uid, Owner: owner, State: state, StartTime: startTime(boot, start, c.ticks), StartTicks: start, MemoryBytes: rss, MemoryPercent: 100 * float64(rss) / float64(memTotal)}
		if prior, ok := c.previous[pid]; ok && prior.start == start && cpu >= prior.cpu && now.After(prior.at) {
			value := 100 * float64(cpu-prior.cpu) / float64(c.ticks) / now.Sub(prior.at).Seconds()
			p.CPUPercent = &value
		}
		current[pid] = reading{start: start, cpu: cpu, at: now}
		items = append(items, p)
	}
	c.previous = current
	sort.Slice(items, func(i, j int) bool { return items[i].PID < items[j].PID })
	return items, nil
}

func readBootTime(path string) (int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "btime" {
			return strconv.ParseInt(fields[1], 10, 64)
		}
	}
	return 0, errors.New("boot time unavailable")
}

func readMemTotal(path string) (uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 3 && fields[0] == "MemTotal:" && fields[2] == "kB" {
			v, e := strconv.ParseUint(fields[1], 10, 64)
			if e != nil || v == 0 || v > ^uint64(0)/1024 {
				return 0, errors.New("invalid memory total")
			}
			return v * 1024, nil
		}
	}
	return 0, errors.New("memory total unavailable")
}

func parseStat(data []byte) (name, state string, ppid int, cpu, start uint64, err error) {
	line := strings.TrimSpace(string(data))
	open := strings.IndexByte(line, '(')
	close := strings.LastIndexByte(line, ')')
	if open < 0 || close <= open {
		err = errors.New("invalid process stat")
		return
	}
	name = line[open+1 : close]
	fields := strings.Fields(line[close+1:])
	if len(fields) < 20 {
		err = errors.New("short process stat")
		return
	}
	state = map[string]string{"R": "running", "S": "sleeping", "D": "disk_sleep", "T": "stopped", "Z": "zombie", "I": "idle"}[fields[0]]
	if state == "" {
		state = fields[0]
	}
	ppid, err = strconv.Atoi(fields[1])
	if err != nil {
		return
	}
	user, err := strconv.ParseUint(fields[11], 10, 64)
	if err != nil {
		return
	}
	system, err := strconv.ParseUint(fields[12], 10, 64)
	if err != nil {
		return
	}
	if ^uint64(0)-user < system {
		err = errors.New("CPU time overflow")
		return
	}
	cpu = user + system
	start, err = strconv.ParseUint(fields[19], 10, 64)
	return
}

func parseStatus(data []byte) (uid int, rss uint64, err error) {
	hasUID, hasRSS := false, false
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "Uid:":
			uid, err = strconv.Atoi(fields[1])
			hasUID = err == nil
		case "VmRSS:":
			if len(fields) != 3 || fields[2] != "kB" {
				return 0, 0, errors.New("invalid VmRSS")
			}
			var value uint64
			value, err = strconv.ParseUint(fields[1], 10, 64)
			if err == nil && value <= ^uint64(0)/1024 {
				rss = value * 1024
				hasRSS = true
			}
		}
	}
	if !hasUID || !hasRSS {
		return 0, 0, errors.New("process status unavailable")
	}
	return uid, rss, nil
}

func readOwners(path string) map[int]string {
	owners := make(map[int]string)
	data, err := os.ReadFile(path)
	if err != nil {
		return owners
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Split(line, ":")
		if len(fields) < 3 {
			continue
		}
		uid, err := strconv.Atoi(fields[2])
		if err == nil {
			owners[uid] = fields[0]
		}
	}
	return owners
}

func startTime(boot int64, ticks, clockTicks uint64) time.Time {
	seconds := int64(ticks / clockTicks)
	nanos := int64(ticks%clockTicks) * int64(time.Second) / int64(clockTicks)
	return time.Unix(boot+seconds, nanos).UTC()
}
