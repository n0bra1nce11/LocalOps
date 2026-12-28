package observability

import (
	"sort"
	"sync"
)

// Condition is one local collector observation. Unavailable samples preserve
// pending and active state rather than being interpreted as healthy.
type Condition struct {
	Rule      string  `json:"rule"`
	Target    string  `json:"target"`
	Firing    bool    `json:"-"`
	Value     float64 `json:"-"`
	Available bool    `json:"-"`
}
type Alert struct {
	Rule         string `json:"rule"`
	Target       string `json:"target"`
	State        string `json:"state"`
	Acknowledged bool   `json:"acknowledged"`
	Notify       bool   `json:"-"`
}
type alertState struct {
	active       bool
	acknowledged bool
	pending      int
	clearing     int
}
type AlertEngine struct {
	mu     sync.Mutex
	states map[string]*alertState
}

func NewAlertEngine() *AlertEngine        { return &AlertEngine{states: make(map[string]*alertState)} }
func alertKey(rule, target string) string { return rule + "\x00" + target }
func (e *AlertEngine) Observe(conditions []Condition) []Alert {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.states == nil {
		e.states = make(map[string]*alertState)
	}
	out := make([]Alert, 0)
	seen := make(map[string]bool, len(conditions))
	for _, c := range conditions {
		if !c.Available || c.Rule == "" || c.Target == "" {
			continue
		}
		key := alertKey(c.Rule, c.Target)
		if seen[key] {
			continue
		}
		seen[key] = true
		state := e.states[key]
		if state == nil {
			if (c.Rule == "disk_high" && c.Value < 90) || (c.Rule != "disk_high" && !c.Firing) {
				continue
			}
			state = &alertState{}
			e.states[key] = state
		}
		firing := c.Firing
		if c.Rule == "disk_high" {
			if state.active {
				firing = c.Value >= 85
			} else {
				firing = c.Value >= 90
			}
		}
		if firing {
			state.clearing = 0
			if state.active {
				continue
			}
			state.pending++
			if state.pending < 2 {
				continue
			}
			state.active = true
			state.pending = 0
			state.acknowledged = false
			out = append(out, Alert{Rule: c.Rule, Target: c.Target, State: "firing", Notify: true})
		} else {
			state.pending = 0
			if !state.active {
				delete(e.states, key)
				continue
			}
			state.clearing++
			if state.clearing < 2 {
				continue
			}
			state.active = false
			state.clearing = 0
			delete(e.states, key)
			out = append(out, Alert{Rule: c.Rule, Target: c.Target, State: "resolved"})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return alertKey(out[i].Rule, out[i].Target) < alertKey(out[j].Rule, out[j].Target)
	})
	return out
}
func (e *AlertEngine) Acknowledge(rule, target string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	state := e.states[alertKey(rule, target)]
	if state == nil || !state.active {
		return false
	}
	state.acknowledged = true
	return true
}
func (e *AlertEngine) Active() []Alert {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []Alert{}
	for key, state := range e.states {
		if !state.active {
			continue
		}
		for i := 0; i < len(key); i++ {
			if key[i] == 0 {
				out = append(out, Alert{Rule: key[:i], Target: key[i+1:], State: "firing", Acknowledged: state.acknowledged})
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return alertKey(out[i].Rule, out[i].Target) < alertKey(out[j].Rule, out[j].Target)
	})
	return out
}

// AlertRules are opt-in and stored in the protected local database.
type AlertRules struct {
	DiskHigh           bool `json:"disk_high"`
	ServiceFailed      bool `json:"service_failed"`
	ContainerUnhealthy bool `json:"container_unhealthy"`
	Desktop            bool `json:"desktop"`
}

func (e *AlertEngine) Restore(alerts []Alert) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.states == nil {
		e.states = make(map[string]*alertState)
	}
	for _, a := range alerts {
		if a.State == "firing" {
			e.states[alertKey(a.Rule, a.Target)] = &alertState{active: true, acknowledged: a.Acknowledged}
		}
	}
}

func (e *AlertEngine) RemoveDisabled(r AlertRules) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for key := range e.states {
		for i := 0; i < len(key); i++ {
			if key[i] == 0 {
				rule := key[:i]
				if (rule == "disk_high" && !r.DiskHigh) || (rule == "service_failed" && !r.ServiceFailed) || (rule == "container_unhealthy" && !r.ContainerUnhealthy) {
					delete(e.states, key)
				}
				break
			}
		}
	}
}
