package docker

import (
	"context"
	"errors"
	"math"

	"github.com/moby/moby/client"
)

type DiskUsageReader interface {
	DiskUsage(context.Context, client.DiskUsageOptions) (client.DiskUsageResult, error)
	Close() error
}

type DiskUsageCollector struct {
	Open func() (DiskUsageReader, error)
}

type DiskUsage struct {
	ContainersBytes int64 `json:"containers_bytes"`
	ImagesBytes     int64 `json:"images_bytes"`
	VolumesBytes    int64 `json:"volumes_bytes"`
	BuildCacheBytes int64 `json:"build_cache_bytes"`
	TotalBytes      int64 `json:"total_bytes"`
	ContainerCount  int64 `json:"container_count"`
	ImageCount      int64 `json:"image_count"`
	VolumeCount     int64 `json:"volume_count"`
	BuildCacheCount int64 `json:"build_cache_count"`
}

func NewDiskUsageCollector() DiskUsageCollector {
	return DiskUsageCollector{Open: func() (DiskUsageReader, error) {
		return client.NewClientWithOpts(client.WithHost("unix:///var/run/docker.sock"), client.WithAPIVersionNegotiation())
	}}
}

func (c DiskUsageCollector) Read(ctx context.Context) (DiskUsage, error) {
	if c.Open == nil {
		return DiskUsage{}, errors.New("Docker disk usage unavailable")
	}
	api, err := c.Open()
	if err != nil {
		return DiskUsage{}, err
	}
	defer api.Close()
	result, err := api.DiskUsage(ctx, client.DiskUsageOptions{Containers: true, Images: true, Volumes: true, BuildCache: true, Verbose: false})
	if err != nil {
		return DiskUsage{}, err
	}
	values := []int64{result.Containers.TotalSize, result.Images.TotalSize, result.Volumes.TotalSize, result.BuildCache.TotalSize}
	total := int64(0)
	for _, value := range values {
		if value < 0 || value > math.MaxInt64-total {
			return DiskUsage{}, errors.New("invalid Docker disk usage")
		}
		total += value
	}
	if result.Containers.TotalCount < 0 || result.Images.TotalCount < 0 || result.Volumes.TotalCount < 0 || result.BuildCache.TotalCount < 0 {
		return DiskUsage{}, errors.New("invalid Docker disk count")
	}
	return DiskUsage{ContainersBytes: values[0], ImagesBytes: values[1], VolumesBytes: values[2], BuildCacheBytes: values[3], TotalBytes: total, ContainerCount: result.Containers.TotalCount, ImageCount: result.Images.TotalCount, VolumeCount: result.Volumes.TotalCount, BuildCacheCount: result.BuildCache.TotalCount}, nil
}
