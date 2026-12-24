package history

import (
	"context"
	"errors"

	"localops/internal/store"
	"localops/internal/system"
)

type Sampler interface {
	Snapshot(context.Context) (system.Snapshot, error)
}
type Writer interface {
	AppendMetric(context.Context, store.MetricSample) error
}

func Record(ctx context.Context, sampler Sampler, writer Writer) error {
	snapshot, err := sampler.Snapshot(ctx)
	if err != nil {
		return err
	}
	if snapshot.MemoryAvailableBytes > snapshot.MemoryTotalBytes {
		return errors.New("available memory exceeds total")
	}
	return writer.AppendMetric(ctx, store.MetricSample{At: snapshot.Timestamp, CPUPercent: snapshot.CPUPercent, MemoryUsedBytes: snapshot.MemoryTotalBytes - snapshot.MemoryAvailableBytes, SwapUsedBytes: snapshot.SwapUsedBytes})
}
