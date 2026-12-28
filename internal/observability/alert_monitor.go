package observability

import (
	"context"
	"errors"
	"sync"
	"time"
)

// AlertMonitor persists a transition before delivering at most one desktop
// notice. Notification failure is nonfatal and never repeats the same episode.
type AlertMonitor struct {
	mu         sync.Mutex
	Engine     *AlertEngine
	Save       func(context.Context, time.Time, Alert) error
	Enabled    func() bool
	Permit     func(context.Context, time.Time, Alert) (bool, error)
	Notify     func(context.Context, Alert) error
	Now        func() time.Time
	lastNotice map[string]time.Time
}

func (m *AlertMonitor) Tick(ctx context.Context, conditions []Condition) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Engine == nil || m.Save == nil {
		return errors.New("alert monitor unavailable")
	}
	now := time.Now().UTC()
	if m.Now != nil {
		now = m.Now().UTC()
	}
	for key, at := range m.lastNotice {
		if now.Sub(at) >= 10*time.Minute {
			delete(m.lastNotice, key)
		}
	}
	seen := make(map[string]bool, len(conditions))
	for _, condition := range conditions {
		key := alertKey(condition.Rule, condition.Target)
		if seen[key] {
			continue
		}
		seen[key] = true
		before := m.Engine.snapshot()
		changed := m.Engine.Observe([]Condition{condition})
		for _, alert := range changed {
			if err := m.Save(ctx, now, alert); err != nil {
				m.Engine.replace(before)
				return err
			}
			if alert.Notify && m.Notify != nil && (m.Enabled == nil || m.Enabled()) {
				allowed := false
				if m.Permit != nil {
					permitted, err := m.Permit(ctx, now, alert)
					allowed = err == nil && permitted
				} else {
					if m.lastNotice == nil {
						m.lastNotice = make(map[string]time.Time)
					}
					key := alertKey(alert.Rule, alert.Target)
					if last := m.lastNotice[key]; last.IsZero() || now.Sub(last) >= 10*time.Minute {
						m.lastNotice[key] = now
						allowed = true
					}
				}
				if allowed {
					_ = m.Notify(ctx, alert)
				}
			}
		}
	}
	return nil
}
func (e *AlertEngine) snapshot() map[string]*alertState {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make(map[string]*alertState, len(e.states))
	for key, state := range e.states {
		copy := *state
		out[key] = &copy
	}
	return out
}
func (e *AlertEngine) replace(state map[string]*alertState) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.states = state
}
