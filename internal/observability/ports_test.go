package observability

import (
	"reflect"
	"testing"

	"localops/internal/ports"
)

func TestBindingsKeepOnlyLocalListenersAndNormalizeIdentity(t *testing.T) {
	sockets := []ports.Socket{
		{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 8080, State: "LISTEN", Binding: "non_loopback"},
		{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 8080, State: "LISTEN", Binding: "non_loopback"},
		{Protocol: "tcp", Family: "ipv4", Address: "127.0.0.1", Port: 9000, State: "ESTABLISHED", Binding: "loopback"},
		{Protocol: "udp", Family: "ipv6", Address: "0:0:0:0:0:0:0:1", Port: 5353, State: "UNCONN", Binding: "loopback"},
		{Protocol: "udp", Family: "ipv4", Address: "127.0.0.1", Port: 0, State: "UNCONN", Binding: "loopback"},
	}
	want := []PortBinding{
		{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 8080, Binding: "non_loopback"},
		{Protocol: "udp", Family: "ipv6", Address: "::1", Port: 5353, Binding: "loopback"},
	}
	if got := Bindings(sockets); !reflect.DeepEqual(got, want) {
		t.Fatalf("bindings = %+v, want %+v", got, want)
	}
}

func TestPortDetectorRequiresApprovedBaselineAndTwoObservations(t *testing.T) {
	baseline := PortBinding{Protocol: "tcp", Family: "ipv4", Address: "127.0.0.1", Port: 9876, Binding: "loopback"}
	newPort := PortBinding{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 3000, Binding: "non_loopback"}
	detector := &PortDetector{}
	if got := detector.Observe([]PortBinding{newPort}); len(got) != 0 {
		t.Fatalf("alerted without baseline: %+v", got)
	}
	detector.SetBaseline([]PortBinding{baseline})
	if got := detector.Observe([]PortBinding{baseline, newPort}); len(got) != 0 {
		t.Fatalf("alerted on first observation: %+v", got)
	}
	if got := detector.Observe([]PortBinding{baseline, newPort}); !reflect.DeepEqual(got, []PortBinding{newPort}) {
		t.Fatalf("second observation = %+v", got)
	}
	if got := detector.Observe([]PortBinding{baseline, newPort}); len(got) != 0 {
		t.Fatalf("duplicate alert: %+v", got)
	}
	if got := detector.Observe([]PortBinding{baseline}); len(got) != 0 {
		t.Fatalf("absence emitted alert: %+v", got)
	}
	if got := detector.Observe([]PortBinding{baseline, newPort}); len(got) != 0 {
		t.Fatalf("one reappearance emitted alert: %+v", got)
	}
	if got := detector.Observe([]PortBinding{baseline, newPort}); !reflect.DeepEqual(got, []PortBinding{newPort}) {
		t.Fatalf("second reappearance = %+v", got)
	}
	detector.SetBaseline([]PortBinding{baseline, newPort})
	if got := detector.Observe([]PortBinding{baseline, newPort}); len(got) != 0 {
		t.Fatalf("replacement baseline emitted alert: %+v", got)
	}
}

func TestPortDetectorClearsPendingPortAfterSuccessfulAbsentSample(t *testing.T) {
	newPort := PortBinding{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 3000, Binding: "non_loopback"}
	detector := &PortDetector{}
	detector.SetBaseline(nil)
	detector.Observe([]PortBinding{newPort})
	detector.Observe(nil)
	if got := detector.Observe([]PortBinding{newPort}); len(got) != 0 {
		t.Fatalf("one observation after absence emitted alert: %+v", got)
	}
}
