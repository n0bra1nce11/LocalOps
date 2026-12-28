package observability

import (
	"context"
	"errors"
	"sync"

	"localops/internal/ports"
)

// PortController serializes baseline replacement with background observation.
type PortController struct {
	mu       sync.Mutex
	Detector *PortDetector
	Collect  func(context.Context) ([]ports.Socket, error)
	Save     func(context.Context, []PortBinding) error
	Record   func(context.Context, PortBinding) error
}

func (c *PortController) View() PortBaselineView {
	if c.Detector == nil {
		return PortBaselineView{Bindings: []PortBinding{}, New: []PortBinding{}}
	}
	return c.Detector.View()
}

func (c *PortController) SaveBaseline(ctx context.Context) (PortBaselineView, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Detector == nil || c.Collect == nil || c.Save == nil {
		return PortBaselineView{}, errors.New("port baseline unavailable")
	}
	sockets, err := c.Collect(ctx)
	if err != nil {
		return PortBaselineView{}, err
	}
	bindings := Bindings(sockets)
	if err := c.Save(ctx, bindings); err != nil {
		return PortBaselineView{}, err
	}
	c.Detector.SetBaseline(bindings)
	return c.Detector.View(), nil
}

func (c *PortController) Tick(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	monitor := PortMonitor{Detector: c.Detector, Collect: c.Collect, Record: c.Record}
	return monitor.Tick(ctx)
}
