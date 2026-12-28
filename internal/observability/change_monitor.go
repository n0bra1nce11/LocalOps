package observability

import (
	"context"
	"errors"
	"localops/internal/docker"
	"localops/internal/services"
	"sync"
	"time"
)

type ChangeMonitor struct {
	mu       sync.Mutex
	Observer *ChangeObserver
	Record   func(context.Context, time.Time, []Change) error
	Now      func() time.Time
}

func (m *ChangeMonitor) Tick(ctx context.Context, svc services.Snapshot, dock docker.Snapshot, started map[string]time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Observer == nil || m.Record == nil {
		return errors.New("change monitor unavailable")
	}
	before := m.Observer.snapshot()
	changes := m.Observer.Observe(svc, dock, started)
	if len(changes) == 0 {
		return nil
	}
	at := time.Now().UTC()
	if m.Now != nil {
		at = m.Now().UTC()
	}
	if err := m.Record(ctx, at, changes); err != nil {
		m.Observer.replace(before)
		return err
	}
	return nil
}

type changeSnapshot struct {
	services   map[string]string
	scopes     map[string]bool
	containers map[string]observedContainer
	dockerSeen bool
}

func (o *ChangeObserver) snapshot() changeSnapshot {
	o.mu.Lock()
	defer o.mu.Unlock()
	s := changeSnapshot{services: make(map[string]string, len(o.services)), scopes: make(map[string]bool, len(o.scopes)), containers: make(map[string]observedContainer, len(o.containers)), dockerSeen: o.dockerSeen}
	for k, v := range o.services {
		s.services[k] = v
	}
	for k, v := range o.scopes {
		s.scopes[k] = v
	}
	for k, v := range o.containers {
		s.containers[k] = v
	}
	return s
}
func (o *ChangeObserver) replace(s changeSnapshot) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.services = s.services
	o.scopes = s.scopes
	o.containers = s.containers
	o.dockerSeen = s.dockerSeen
}
