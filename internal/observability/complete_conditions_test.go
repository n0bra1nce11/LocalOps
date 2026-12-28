package observability

import (
	"localops/internal/docker"
	"localops/internal/services"
	"testing"
)

func TestMissingTargetClearsOnlyWhenItsCollectorIsAvailable(t *testing.T) {
	active := []Alert{{Rule: "service_failed", Target: "user/gone.service", State: "firing"}, {Rule: "container_unhealthy", Target: "abc", State: "firing"}}
	got := CompleteConditions(active, nil, false, services.Snapshot{User: services.Scope{Status: "available"}}, docker.Snapshot{Status: "unavailable"})
	if len(got) != 1 || got[0].Target != "user/gone.service" || got[0].Firing || !got[0].Available {
		t.Fatalf("conditions: %+v", got)
	}
}
