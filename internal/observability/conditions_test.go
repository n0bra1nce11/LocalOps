package observability

import (
	"localops/internal/docker"
	"localops/internal/services"
	"localops/internal/storage"
	"testing"
)

func TestConditionsUseAvailableCollectorDataOnly(t *testing.T) {
	unhealthy := "unhealthy"
	rules := AlertRules{DiskHigh: true, ServiceFailed: true, ContainerUnhealthy: true}
	got := Conditions(rules, []storage.Mount{{MountPoint: "/", Status: "available", Usage: &storage.Usage{Percent: 92}}, {MountPoint: "/missing", Status: "unavailable"}}, services.Snapshot{System: services.Scope{Status: "available", Services: []services.Service{{Name: "demo.service", ActiveState: "failed"}}}, User: services.Scope{Status: "unavailable"}}, docker.Snapshot{Status: "available", Containers: []docker.Container{{ID: "abc", Health: &unhealthy}}})
	if len(got) != 3 {
		t.Fatalf("conditions: %+v", got)
	}
	for _, c := range got {
		if !c.Available {
			t.Fatalf("unavailable: %+v", c)
		}
	}
}

func TestConditionsSkipUnsafeTargets(t *testing.T) {
	rules := AlertRules{DiskHigh: true, ServiceFailed: true}
	got := Conditions(rules, []storage.Mount{{MountPoint: "/bad\nname", Status: "available", Usage: &storage.Usage{Percent: 95}}}, services.Snapshot{User: services.Scope{Status: "available", Services: []services.Service{{Name: "bad\n.service", ActiveState: "failed"}}}}, docker.Snapshot{})
	if len(got) != 0 {
		t.Fatalf("unsafe targets: %+v", got)
	}
}
