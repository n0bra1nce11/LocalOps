package history

import (
	"context"
	"sync"
	"time"

	"localops/internal/store"
)

// Availability records a module failure once per outage and records recovery.
// It intentionally omits error strings, targets and integration metadata.
type Availability struct {
	mu    sync.Mutex
	state map[string]bool
	write func(context.Context, store.Event) error
}

func NewAvailability(write func(context.Context, store.Event) error) *Availability {
	return &Availability{state: make(map[string]bool), write: write}
}

func (a *Availability) Observe(ctx context.Context, module string, available bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	wasAvailable, seen := a.state[module]
	if !seen && available {
		a.state[module] = true
		return nil
	}
	if seen && wasAvailable == available {
		return nil
	}
	event := store.Event{At: time.Now().UTC(), Module: module}
	if available {
		event.Type = "module_recovered"
		event.Outcome = "available"
	} else {
		event.Type = "module_error"
		event.Outcome = "unavailable"
	}
	if err := a.write(ctx, event); err != nil {
		return err
	}
	a.state[module] = available
	return nil
}
