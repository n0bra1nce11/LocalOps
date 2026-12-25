package history

import (
	"context"
	"errors"
	"time"

	"localops/internal/network"
	"localops/internal/store"
)

type NetworkSampler interface {
	List(context.Context) ([]network.Interface, error)
}
type NetworkWriter interface {
	AppendNetwork(context.Context, []store.NetworkSample) error
}

func RecordNetwork(ctx context.Context, at time.Time, sampler NetworkSampler, writer NetworkWriter) error {
	if at.IsZero() {
		return errors.New("network sample time required")
	}
	items, err := sampler.List(ctx)
	if err != nil {
		return err
	}
	samples := make([]store.NetworkSample, 0, len(items))
	for _, item := range items {
		if !item.CountersAvailable {
			continue
		}
		samples = append(samples, store.NetworkSample{At: at, Name: item.Name, DownloadBytesPerSecond: item.DownloadBytesPerSecond, UploadBytesPerSecond: item.UploadBytesPerSecond})
	}
	return writer.AppendNetwork(ctx, samples)
}
