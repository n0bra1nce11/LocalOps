package observability

import "testing"

func TestAlertEngineConsecutiveTransitionsAndAcknowledgement(t *testing.T) {
	e := NewAlertEngine()
	in := []Condition{{Rule: "service_failed", Target: "user/demo.service", Firing: true, Available: true}}
	if got := e.Observe(in); len(got) != 0 {
		t.Fatalf("first sample fired: %+v", got)
	}
	got := e.Observe(in)
	if len(got) != 1 || got[0].State != "firing" || !got[0].Notify {
		t.Fatalf("fire: %+v", got)
	}
	if got := e.Observe(in); len(got) != 0 {
		t.Fatalf("duplicate: %+v", got)
	}
	if !e.Acknowledge("service_failed", "user/demo.service") {
		t.Fatal("ack failed")
	}
	if !e.Active()[0].Acknowledged {
		t.Fatal("ack missing")
	}
	if got := e.Observe([]Condition{{Rule: "service_failed", Target: "user/demo.service", Available: false}}); len(got) != 0 {
		t.Fatalf("unavailable cleared: %+v", got)
	}
	clear := []Condition{{Rule: "service_failed", Target: "user/demo.service", Firing: false, Available: true}}
	if got := e.Observe(clear); len(got) != 0 {
		t.Fatalf("first clear: %+v", got)
	}
	got = e.Observe(clear)
	if len(got) != 1 || got[0].State != "resolved" || got[0].Notify {
		t.Fatalf("resolve: %+v", got)
	}
	if len(e.Active()) != 0 {
		t.Fatal("still active")
	}
}

func TestDiskHysteresis(t *testing.T) {
	e := NewAlertEngine()
	hot := []Condition{{Rule: "disk_high", Target: "/", Value: 91, Available: true}}
	e.Observe(hot)
	e.Observe(hot)
	for _, v := range []float64{89, 86} {
		if got := e.Observe([]Condition{{Rule: "disk_high", Target: "/", Value: v, Available: true}}); len(got) != 0 {
			t.Fatalf("cleared above 85: %+v", got)
		}
	}
	if got := e.Observe([]Condition{{Rule: "disk_high", Target: "/", Value: 84, Available: true}}); len(got) != 0 {
		t.Fatalf("early clear: %+v", got)
	}
	if got := e.Observe([]Condition{{Rule: "disk_high", Target: "/", Value: 84, Available: true}}); len(got) != 1 || got[0].State != "resolved" {
		t.Fatalf("did not clear: %+v", got)
	}
}

func TestUnavailableDoesNotAdvancePending(t *testing.T) {
	e := NewAlertEngine()
	bad := []Condition{{Rule: "container_unhealthy", Target: "abc", Firing: true, Available: true}}
	e.Observe(bad)
	e.Observe([]Condition{{Rule: "container_unhealthy", Target: "abc", Available: false}})
	if got := e.Observe(bad); len(got) != 1 {
		t.Fatalf("pending lost: %+v", got)
	}
}

func TestDuplicateConditionDoesNotCountAsSecondObservation(t *testing.T) {
	e := NewAlertEngine()
	c := Condition{Rule: "service_failed", Target: "user/demo.service", Available: true, Firing: true}
	if got := e.Observe([]Condition{c, c}); len(got) != 0 {
		t.Fatalf("duplicate fired: %+v", got)
	}
}

func TestAlertEngineDoesNotRetainHealthyOrResolvedTargets(t *testing.T) {
	e := NewAlertEngine()
	good := Condition{Rule: "service_failed", Target: "user/demo.service", Available: true}
	e.Observe([]Condition{good})
	if len(e.states) != 0 {
		t.Fatalf("healthy states=%d", len(e.states))
	}
	bad := good
	bad.Firing = true
	e.Observe([]Condition{bad})
	e.Observe([]Condition{bad})
	e.Observe([]Condition{good})
	e.Observe([]Condition{good})
	if len(e.states) != 0 {
		t.Fatalf("resolved states=%d", len(e.states))
	}
}
