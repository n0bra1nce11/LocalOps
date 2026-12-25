package history

import (
	"context"
	"testing"
	"time"

	"localops/internal/network"
	"localops/internal/store"
)

type fakeNetworkSampler struct{ items []network.Interface }

func (f fakeNetworkSampler) List(context.Context) ([]network.Interface, error) { return f.items, nil }

type fakeNetworkWriter struct{ samples []store.NetworkSample }

func (f *fakeNetworkWriter) AppendNetwork(_ context.Context, samples []store.NetworkSample) error {
	f.samples = samples
	return nil
}

func TestRecordNetworkPreservesUnavailableRates(t *testing.T) {
	at := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	down, up := 10.5, 2.5
	sampler := fakeNetworkSampler{items: []network.Interface{{Name: "eth0", CountersAvailable: true, DownloadBytesPerSecond: &down, UploadBytesPerSecond: &up}, {Name: "lo", CountersAvailable: true}}}
	writer := &fakeNetworkWriter{}
	if err := RecordNetwork(context.Background(), at, sampler, writer); err != nil {
		t.Fatal(err)
	}
	if len(writer.samples) != 2 || writer.samples[0].Name != "eth0" || writer.samples[0].DownloadBytesPerSecond == nil || *writer.samples[0].DownloadBytesPerSecond != down || writer.samples[1].DownloadBytesPerSecond != nil {
		t.Fatalf("samples=%+v", writer.samples)
	}
}
