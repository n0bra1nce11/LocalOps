package observability

import (
	"localops/internal/docker"
	"localops/internal/services"
	"testing"
	"time"
)

func TestChangeObserverRecordsTransitionsOnlyAfterBaseline(t *testing.T) {
	o := &ChangeObserver{}
	at := time.Now().UTC()
	healthy := "healthy"
	unhealthy := "unhealthy"
	svc := services.Snapshot{System: services.Scope{Status: "available", Services: []services.Service{{Name: "demo.service", ActiveState: "active"}}}}
	dock := docker.Snapshot{Status: "available", Containers: []docker.Container{{ID: "abc", State: "running", Health: &healthy}}}
	details := map[string]time.Time{"abc": at}
	if got := o.Observe(svc, dock, details); len(got) != 0 {
		t.Fatalf("first sample: %+v", got)
	}
	svc.System.Services[0].ActiveState = "failed"
	dock.Containers[0].Health = &unhealthy
	details["abc"] = at.Add(time.Minute)
	got := o.Observe(svc, dock, details)
	if len(got) != 3 {
		t.Fatalf("transitions: %+v", got)
	}
	if got := o.Observe(svc, dock, details); len(got) != 0 {
		t.Fatalf("duplicates: %+v", got)
	}
	svc.System.Status = "unavailable"
	dock.Status = "unavailable"
	if got := o.Observe(svc, dock, nil); len(got) != 0 {
		t.Fatalf("unavailable: %+v", got)
	}
	svc.System.Status = "available"
	svc.System.Services[0].ActiveState = "active"
	dock.Status = "available"
	dock.Containers[0].Health = &healthy
	got = o.Observe(svc, dock, details)
	if len(got) != 2 {
		t.Fatalf("recovery: %+v", got)
	}
}

func TestChangeObserverKeepsStartIdentityWhenInspectUnavailable(t *testing.T) {
	o := &ChangeObserver{}
	at := time.Now().UTC()
	dock := docker.Snapshot{Status: "available", Containers: []docker.Container{{ID: "abc", State: "running"}}}
	o.Observe(services.Snapshot{}, dock, map[string]time.Time{"abc": at})
	o.Observe(services.Snapshot{}, dock, nil)
	got := o.Observe(services.Snapshot{}, dock, map[string]time.Time{"abc": at.Add(time.Minute)})
	if len(got) != 1 || got[0].Outcome != "restarted" {
		t.Fatalf("restart: %+v", got)
	}
}

func TestChangeObserverDropsDisappearedTargetsAfterSuccessfulSnapshot(t *testing.T) {
	o := &ChangeObserver{}
	svc := services.Snapshot{System: services.Scope{Status: "available", Services: []services.Service{{Name: "old.service", ActiveState: "active"}}}}
	dock := docker.Snapshot{Status: "available", Containers: []docker.Container{{ID: "abc", State: "running"}}}
	o.Observe(svc, dock, nil)
	svc.System.Services = nil
	dock.Containers = nil
	o.Observe(svc, dock, nil)
	if len(o.services) != 0 || len(o.containers) != 0 {
		t.Fatalf("stale entries services=%d containers=%d", len(o.services), len(o.containers))
	}
}
