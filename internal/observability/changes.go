package observability

import (
	"localops/internal/docker"
	"localops/internal/services"
	"sort"
	"strings"
	"sync"
	"time"
)

type Change struct {
	Type    string `json:"type"`
	Module  string `json:"module"`
	Outcome string `json:"outcome"`
	Target  string `json:"target"`
}
type observedContainer struct {
	state   string
	health  string
	started time.Time
}
type ChangeObserver struct {
	mu         sync.Mutex
	services   map[string]string
	scopes     map[string]bool
	containers map[string]observedContainer
	dockerSeen bool
}

func (o *ChangeObserver) Observe(svc services.Snapshot, dock docker.Snapshot, started map[string]time.Time) []Change {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.services == nil {
		o.services = make(map[string]string)
	}
	if o.scopes == nil {
		o.scopes = make(map[string]bool)
	}
	if o.containers == nil {
		o.containers = make(map[string]observedContainer)
	}
	out := []Change{}
	for _, scope := range []struct {
		name string
		data services.Scope
	}{{"system", svc.System}, {"user", svc.User}} {
		if scope.data.Status != "available" {
			continue
		}
		seen := make(map[string]bool, len(scope.data.Services))
		for _, unit := range scope.data.Services {
			if !validTarget(scope.name + "/" + unit.Name) {
				continue
			}
			key := scope.name + "/" + unit.Name
			seen[key] = true
			old, exists := o.services[key]
			now := unit.ActiveState
			if exists && old != now {
				if now == "failed" {
					out = append(out, Change{Type: "service_change", Module: "services", Outcome: "failed", Target: key})
				} else if old == "failed" {
					out = append(out, Change{Type: "service_change", Module: "services", Outcome: "recovered", Target: key})
				}
			} else if !exists && o.scopes[scope.name] && now == "failed" {
				out = append(out, Change{Type: "service_change", Module: "services", Outcome: "failed", Target: key})
			}
			o.services[key] = now
		}
		for key := range o.services {
			if strings.HasPrefix(key, scope.name+"/") && !seen[key] {
				delete(o.services, key)
			}
		}
		o.scopes[scope.name] = true
	}
	if dock.Status == "available" {
		seen := make(map[string]bool, len(dock.Containers))
		for _, container := range dock.Containers {
			if !validTarget(container.ID) {
				continue
			}
			seen[container.ID] = true
			now := observedContainer{state: container.State, started: started[container.ID]}
			if container.Health != nil {
				now.health = *container.Health
			}
			old, exists := o.containers[container.ID]
			if exists && now.started.IsZero() {
				now.started = old.started
			}
			if exists {
				if !now.started.IsZero() && !old.started.IsZero() && now.started.After(old.started) {
					out = append(out, Change{Type: "container_change", Module: "docker", Outcome: "restarted", Target: container.ID})
				}
				if now.health != old.health && now.health != "" {
					out = append(out, Change{Type: "container_change", Module: "docker", Outcome: now.health, Target: container.ID})
				}
			} else if o.dockerSeen && now.health == "unhealthy" {
				out = append(out, Change{Type: "container_change", Module: "docker", Outcome: "unhealthy", Target: container.ID})
			}
			o.containers[container.ID] = now
		}
		for id := range o.containers {
			if !seen[id] {
				delete(o.containers, id)
			}
		}
		o.dockerSeen = true
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Module != out[j].Module {
			return out[i].Module < out[j].Module
		}
		if out[i].Target != out[j].Target {
			return out[i].Target < out[j].Target
		}
		return out[i].Outcome < out[j].Outcome
	})
	return out
}
