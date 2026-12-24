package docker

import (
	"context"
	"errors"
	"testing"

	"github.com/moby/moby/client"
)

type fakeDiskUsageClient struct {
	result  client.DiskUsageResult
	options client.DiskUsageOptions
	closed  bool
	err     error
}

func (f *fakeDiskUsageClient) DiskUsage(_ context.Context, options client.DiskUsageOptions) (client.DiskUsageResult, error) {
	f.options = options
	return f.result, f.err
}
func (f *fakeDiskUsageClient) Close() error { f.closed = true; return nil }

func TestDiskUsageReturnsSummaryWithoutVerboseItems(t *testing.T) {
	fake := &fakeDiskUsageClient{result: client.DiskUsageResult{Containers: client.ContainersDiskUsage{TotalSize: 100, TotalCount: 2}, Images: client.ImagesDiskUsage{TotalSize: 200, TotalCount: 3}, Volumes: client.VolumesDiskUsage{TotalSize: 300, TotalCount: 4}, BuildCache: client.BuildCacheDiskUsage{TotalSize: 400, TotalCount: 5}}}
	collector := DiskUsageCollector{Open: func() (DiskUsageReader, error) { return fake, nil }}
	got, err := collector.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.ContainersBytes != 100 || got.ImagesBytes != 200 || got.VolumesBytes != 300 || got.BuildCacheBytes != 400 || got.TotalBytes != 1000 || got.ContainerCount != 2 || got.ImageCount != 3 || got.VolumeCount != 4 || got.BuildCacheCount != 5 {
		t.Fatalf("disk usage=%+v", got)
	}
	if fake.options.Verbose || !fake.options.Containers || !fake.options.Images || !fake.options.Volumes || !fake.options.BuildCache || !fake.closed {
		t.Fatalf("options=%+v closed=%v", fake.options, fake.closed)
	}
}

func TestDiskUsageFailsClosedOnUnavailableAndInvalidTotals(t *testing.T) {
	fake := &fakeDiskUsageClient{err: errors.New("permission denied")}
	collector := DiskUsageCollector{Open: func() (DiskUsageReader, error) { return fake, nil }}
	if _, err := collector.Read(context.Background()); err == nil {
		t.Fatal("permission denial ignored")
	}
	fake.err = nil
	fake.result.Containers.TotalSize = -1
	if _, err := collector.Read(context.Background()); err == nil {
		t.Fatal("negative total accepted")
	}
}
