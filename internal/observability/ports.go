package observability

import (
	"net"
	"sort"
	"strconv"
	"sync"

	"localops/internal/ports"
)

// PortBinding is a stable local socket identity. PID and process name are
// intentionally excluded because they can change without a binding change.
type PortBinding struct {
	Protocol string `json:"protocol"`
	Family   string `json:"family"`
	Address  string `json:"address"`
	Port     uint16 `json:"port"`
	Binding  string `json:"binding"`
}

func (b PortBinding) Key() string {
	return b.Protocol + "|" + b.Family + "|" + b.Address + "|" + strconv.FormatUint(uint64(b.Port), 10)
}

func (b PortBinding) Valid() bool {
	ip := net.ParseIP(b.Address)
	if ip == nil || b.Port == 0 || (b.Protocol != "tcp" && b.Protocol != "udp") || (b.Family != "ipv4" && b.Family != "ipv6") {
		return false
	}
	if (b.Family == "ipv4") != (ip.To4() != nil) {
		return false
	}
	if b.Address != ip.String() {
		return false
	}
	return (ip.IsLoopback() && b.Binding == "loopback") || (!ip.IsLoopback() && b.Binding == "non_loopback")
}

// Bindings filters the local socket inventory to listening or bound sockets.
func Bindings(sockets []ports.Socket) []PortBinding {
	unique := make(map[string]PortBinding)
	for _, socket := range sockets {
		if (socket.Protocol != "tcp" || socket.State != "LISTEN") && (socket.Protocol != "udp" || socket.State != "UNCONN") {
			continue
		}
		ip := net.ParseIP(socket.Address)
		if ip == nil {
			continue
		}
		binding := "non_loopback"
		if ip.IsLoopback() {
			binding = "loopback"
		}
		item := PortBinding{Protocol: socket.Protocol, Family: socket.Family, Address: ip.String(), Port: socket.Port, Binding: binding}
		if item.Valid() {
			unique[item.Key()] = item
		}
	}
	out := make([]PortBinding, 0, len(unique))
	for _, item := range unique {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key() < out[j].Key() })
	return out
}

// PortDetector emits a new binding once on its second consecutive successful
// observation. Callers do not call Observe when the collector fails.
type PortDetector struct {
	mu         sync.Mutex
	configured bool
	baseline   map[string]PortBinding
	seen       map[string]int
	emitted    map[string]bool
	current    map[string]PortBinding
}

type PortBaselineView struct {
	Configured bool          `json:"configured"`
	Bindings   []PortBinding `json:"bindings"`
	New        []PortBinding `json:"new"`
}

func (d *PortDetector) SetBaseline(bindings []PortBinding) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.configured = true
	d.baseline = make(map[string]PortBinding, len(bindings))
	for _, item := range bindings {
		if item.Valid() {
			d.baseline[item.Key()] = item
		}
	}
	d.seen = make(map[string]int)
	d.emitted = make(map[string]bool)
	d.current = make(map[string]PortBinding)
}

func (d *PortDetector) Observe(bindings []PortBinding) []PortBinding {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.configured {
		return nil
	}
	if d.seen == nil {
		d.seen = make(map[string]int)
	}
	if d.emitted == nil {
		d.emitted = make(map[string]bool)
	}
	current := make(map[string]bool, len(bindings))
	d.current = make(map[string]PortBinding, len(bindings))
	var events []PortBinding
	for _, item := range bindings {
		if !item.Valid() || current[item.Key()] {
			continue
		}
		key := item.Key()
		current[key] = true
		d.current[key] = item
		if _, baseline := d.baseline[key]; baseline {
			continue
		}
		if d.seen[key] < 2 {
			d.seen[key]++
		}
		if d.seen[key] == 2 && !d.emitted[key] {
			d.emitted[key] = true
			events = append(events, item)
		}
	}
	for key := range d.seen {
		if !current[key] {
			delete(d.seen, key)
			delete(d.emitted, key)
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].Key() < events[j].Key() })
	return events
}

func (d *PortDetector) Retry(item PortBinding) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.emitted, item.Key())
}

func (d *PortDetector) View() PortBaselineView {
	d.mu.Lock()
	defer d.mu.Unlock()
	view := PortBaselineView{Configured: d.configured, Bindings: make([]PortBinding, 0, len(d.baseline)), New: []PortBinding{}}
	for _, item := range d.baseline {
		view.Bindings = append(view.Bindings, item)
	}
	for key, item := range d.current {
		if _, baseline := d.baseline[key]; !baseline && d.seen[key] >= 2 {
			view.New = append(view.New, item)
		}
	}
	sort.Slice(view.Bindings, func(i, j int) bool { return view.Bindings[i].Key() < view.Bindings[j].Key() })
	sort.Slice(view.New, func(i, j int) bool { return view.New[i].Key() < view.New[j].Key() })
	return view
}
