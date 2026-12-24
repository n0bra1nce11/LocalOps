package docker

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/moby/moby/client"
)

type fakeStatsClient struct {
	body    string
	options client.ContainerStatsOptions
	id      string
	closed  bool
}

func (f *fakeStatsClient) ContainerStats(_ context.Context, id string, options client.ContainerStatsOptions) (client.ContainerStatsResult, error) {
	f.id = id
	f.options = options
	return client.ContainerStatsResult{Body: io.NopCloser(strings.NewReader(f.body))}, nil
}
func (f *fakeStatsClient) Close() error { f.closed = true; return nil }

const statsID = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestStatsComputesCPUAndMemoryFromBoundedOneShot(t *testing.T) {
	clientFake := &fakeStatsClient{body: `{"id":"` + statsID + `","cpu_stats":{"cpu_usage":{"total_usage":300},"system_cpu_usage":1000,"online_cpus":4},"precpu_stats":{"cpu_usage":{"total_usage":100},"system_cpu_usage":600},"memory_stats":{"usage":500,"limit":1000}}`}
	collector := StatsCollector{Open: func() (StatsReader, error) { return clientFake, nil }}
	got, err := collector.Read(context.Background(), statsID)
	if err != nil {
		t.Fatal(err)
	}
	if got.CPUPercent == nil || *got.CPUPercent != 200 || got.MemoryUsedBytes != 500 || got.MemoryLimitBytes != 1000 || got.MemoryPercent == nil || *got.MemoryPercent != 50 {
		t.Fatalf("stats=%+v", got)
	}
	if clientFake.id != statsID || clientFake.options.Stream || !clientFake.options.IncludePreviousSample || !clientFake.closed {
		t.Fatalf("client=%+v", clientFake)
	}
}

func TestStatsRejectsInvalidIDMismatchAndOversize(t *testing.T) {
	clientFake := &fakeStatsClient{body: `{"id":"other"}`}
	collector := StatsCollector{Open: func() (StatsReader, error) { return clientFake, nil }}
	if _, err := collector.Read(context.Background(), "short"); err == nil {
		t.Fatal("short ID accepted")
	}
	if _, err := collector.Read(context.Background(), statsID); err == nil {
		t.Fatal("mismatched ID accepted")
	}
	clientFake.body = strings.Repeat("x", 1048577)
	if _, err := collector.Read(context.Background(), statsID); err == nil {
		t.Fatal("oversized stats accepted")
	}
}

func TestStatsDistinguishesMissingPreviousSampleFromZeroCPU(t *testing.T) {
	clientFake := &fakeStatsClient{body: `{"id":"` + statsID + `","cpu_stats":{"cpu_usage":{"total_usage":100},"system_cpu_usage":1000,"online_cpus":4},"memory_stats":{"usage":0,"limit":0}}`}
	collector := StatsCollector{Open: func() (StatsReader, error) { return clientFake, nil }}
	got, err := collector.Read(context.Background(), statsID)
	if err != nil {
		t.Fatal(err)
	}
	if got.CPUPercent != nil || got.MemoryPercent != nil {
		t.Fatalf("missing values shown as zero: %+v", got)
	}
}
