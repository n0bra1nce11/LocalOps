package observability

import (
	"localops/internal/docker"
	"localops/internal/services"
	"localops/internal/storage"
)

// Conditions converts read-only local snapshots into bounded alert inputs.
func Conditions(rules AlertRules, mounts []storage.Mount, svc services.Snapshot, containers docker.Snapshot) []Condition {
	out := make([]Condition, 0)
	if rules.DiskHigh {
		for _, m := range mounts {
			if m.Status == "available" && m.Usage != nil && validTarget(m.MountPoint) {
				out = append(out, Condition{Rule: "disk_high", Target: m.MountPoint, Value: m.Usage.Percent, Available: true})
			}
		}
	}
	if rules.ServiceFailed {
		for _, scope := range []struct {
			name  string
			value services.Scope
		}{{"system", svc.System}, {"user", svc.User}} {
			if scope.value.Status != "available" {
				continue
			}
			for _, unit := range scope.value.Services {
				if validTarget(scope.name + "/" + unit.Name) {
					out = append(out, Condition{Rule: "service_failed", Target: scope.name + "/" + unit.Name, Firing: unit.ActiveState == "failed", Available: true})
				}
			}
		}
	}
	if rules.ContainerUnhealthy && containers.Status == "available" {
		for _, c := range containers.Containers {
			if validTarget(c.ID) && c.Health != nil {
				out = append(out, Condition{Rule: "container_unhealthy", Target: c.ID, Firing: *c.Health == "unhealthy", Available: true})
			}
		}
	}
	return out
}
