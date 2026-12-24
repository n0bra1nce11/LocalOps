package network

import (
	"bufio"
	"context"
	"errors"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type InterfaceInfo struct {
	Name      string
	Up        bool
	Addresses []string
}

type Interface struct {
	Name                   string   `json:"name"`
	Status                 string   `json:"status"`
	Addresses              []string `json:"addresses"`
	CountersAvailable      bool     `json:"counters_available"`
	ReceivedBytes          uint64   `json:"received_bytes"`
	TransmittedBytes       uint64   `json:"transmitted_bytes"`
	DownloadBytesPerSecond *float64 `json:"download_bytes_per_second"`
	UploadBytesPerSecond   *float64 `json:"upload_bytes_per_second"`
}

type counters struct {
	rx, tx uint64
	at     time.Time
}

type Collector struct {
	path     string
	list     func() ([]InterfaceInfo, error)
	now      func() time.Time
	mu       sync.Mutex
	previous map[string]counters
}

func New(procNetDevPath string, list func() ([]InterfaceInfo, error)) *Collector {
	return &Collector{path: procNetDevPath, list: list, now: time.Now, previous: make(map[string]counters)}
}

func RealInterfaces() ([]InterfaceInfo, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	items := make([]InterfaceInfo, 0, len(interfaces))
	for _, item := range interfaces {
		addresses, err := item.Addrs()
		if err != nil {
			return nil, err
		}
		values := make([]string, 0, len(addresses))
		for _, address := range addresses {
			values = append(values, address.String())
		}
		items = append(items, InterfaceInfo{Name: item.Name, Up: item.Flags&net.FlagUp != 0, Addresses: values})
	}
	return items, nil
}

func (c *Collector) List(ctx context.Context) ([]Interface, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil, err
	}
	values, err := parseDev(data)
	if err != nil {
		return nil, err
	}
	info, err := c.list()
	if err != nil {
		return nil, err
	}
	items := make([]Interface, 0, len(info))
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	current := make(map[string]counters)
	for _, entry := range info {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		status := "down"
		if entry.Up {
			status = "up"
		}
		item := Interface{Name: entry.Name, Status: status, Addresses: entry.Addresses}
		if entry.Addresses == nil {
			item.Addresses = []string{}
		}
		if value, ok := values[entry.Name]; ok {
			item.CountersAvailable = true
			item.ReceivedBytes = value.rx
			item.TransmittedBytes = value.tx
			if prior, ok := c.previous[entry.Name]; ok && now.After(prior.at) && value.rx >= prior.rx && value.tx >= prior.tx {
				elapsed := now.Sub(prior.at).Seconds()
				down := float64(value.rx-prior.rx) / elapsed
				up := float64(value.tx-prior.tx) / elapsed
				item.DownloadBytesPerSecond = &down
				item.UploadBytesPerSecond = &up
			}
			current[entry.Name] = counters{rx: value.rx, tx: value.tx, at: now}
		}
		items = append(items, item)
	}
	c.previous = current
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func parseDev(data []byte) (map[string]counters, error) {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for i := 0; i < 2; i++ {
		if !scanner.Scan() {
			return nil, errors.New("invalid network table")
		}
	}
	values := make(map[string]counters)
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), ":", 2)
		if len(parts) != 2 {
			return nil, errors.New("invalid interface row")
		}
		name := strings.TrimSpace(parts[0])
		fields := strings.Fields(parts[1])
		if name == "" || len(fields) < 16 {
			return nil, errors.New("invalid interface counters")
		}
		rx, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return nil, err
		}
		tx, err := strconv.ParseUint(fields[8], 10, 64)
		if err != nil {
			return nil, err
		}
		values[name] = counters{rx: rx, tx: tx}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}
