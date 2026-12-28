package observability

import (
	"context"
	"errors"

	"localops/internal/ports"
)

type PortMonitor struct {
	Detector *PortDetector
	Collect  func(context.Context) ([]ports.Socket, error)
	Record   func(context.Context, PortBinding) error
}

func (m *PortMonitor) Tick(ctx context.Context) error {
	if m.Detector == nil || m.Collect == nil || m.Record == nil {
		return errors.New("port monitor unavailable")
	}
	sockets, err := m.Collect(ctx)
	if err != nil {
		return err
	}
	events := m.Detector.Observe(Bindings(sockets))
	for i, item := range events {
		if err := m.Record(ctx, item); err != nil {
			for _, retry := range events[i:] {
				m.Detector.Retry(retry)
			}
			return err
		}
	}
	return nil
}
