package docker

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type StatsReader interface {
	ContainerStats(context.Context, string, client.ContainerStatsOptions) (client.ContainerStatsResult, error)
	Close() error
}

type StatsCollector struct{ Open func() (StatsReader, error) }

type Stats struct {
	ID               string    `json:"id"`
	Timestamp        time.Time `json:"timestamp"`
	CPUPercent       *float64  `json:"cpu_percent"`
	MemoryUsedBytes  uint64    `json:"memory_used_bytes"`
	MemoryLimitBytes uint64    `json:"memory_limit_bytes"`
	MemoryPercent    *float64  `json:"memory_percent"`
}

var fullIDPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func NewStatsCollector() StatsCollector {
	return StatsCollector{Open: func() (StatsReader, error) {
		return client.NewClientWithOpts(client.WithHost("unix:///var/run/docker.sock"), client.WithAPIVersionNegotiation())
	}}
}

func (c StatsCollector) Read(ctx context.Context, id string) (Stats, error) {
	if !fullIDPattern.MatchString(id) || c.Open == nil {
		return Stats{}, errors.New("invalid Docker stats target")
	}
	api, err := c.Open()
	if err != nil {
		return Stats{}, err
	}
	defer api.Close()
	result, err := api.ContainerStats(ctx, id, client.ContainerStatsOptions{Stream: false, IncludePreviousSample: true})
	if err != nil {
		return Stats{}, err
	}
	defer result.Body.Close()
	const maxBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(result.Body, maxBytes+1))
	if err != nil {
		return Stats{}, err
	}
	if len(data) > maxBytes {
		return Stats{}, errors.New("Docker stats too large")
	}
	var raw container.StatsResponse
	if err := json.Unmarshal(data, &raw); err != nil {
		return Stats{}, err
	}
	if raw.ID != id {
		return Stats{}, errors.New("Docker stats identity changed")
	}
	out := Stats{ID: id, Timestamp: raw.Read, MemoryUsedBytes: raw.MemoryStats.Usage, MemoryLimitBytes: raw.MemoryStats.Limit}
	if raw.PreCPUStats.SystemUsage > 0 && raw.CPUStats.CPUUsage.TotalUsage >= raw.PreCPUStats.CPUUsage.TotalUsage && raw.CPUStats.SystemUsage > raw.PreCPUStats.SystemUsage {
		cpuDelta := raw.CPUStats.CPUUsage.TotalUsage - raw.PreCPUStats.CPUUsage.TotalUsage
		systemDelta := raw.CPUStats.SystemUsage - raw.PreCPUStats.SystemUsage
		if raw.CPUStats.OnlineCPUs > 0 && cpuDelta > 0 {
			value := float64(cpuDelta) / float64(systemDelta) * float64(raw.CPUStats.OnlineCPUs) * 100
			out.CPUPercent = &value
		}
	}
	if out.MemoryLimitBytes > 0 {
		value := float64(out.MemoryUsedBytes) / float64(out.MemoryLimitBytes) * 100
		out.MemoryPercent = &value
	}
	return out, nil
}
