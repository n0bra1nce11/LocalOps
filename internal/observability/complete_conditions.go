package observability

import (
	"localops/internal/docker"
	"localops/internal/services"
	"strings"
)

// CompleteConditions resolves disappeared targets only after their source has
// reported a successful inventory. An unavailable integration preserves state.
func CompleteConditions(active []Alert, conditions []Condition, storageAvailable bool, svc services.Snapshot, dock docker.Snapshot) []Condition {
	out := append([]Condition{}, conditions...)
	seen := make(map[string]bool, len(conditions))
	for _, c := range conditions {
		seen[alertKey(c.Rule, c.Target)] = true
	}
	for _, a := range active {
		if seen[alertKey(a.Rule, a.Target)] {
			continue
		}
		available := false
		switch a.Rule {
		case "disk_high":
			available = storageAvailable
		case "service_failed":
			if strings.HasPrefix(a.Target, "system/") {
				available = svc.System.Status == "available"
			} else if strings.HasPrefix(a.Target, "user/") {
				available = svc.User.Status == "available"
			}
		case "container_unhealthy":
			available = dock.Status == "available"
		}
		if available {
			out = append(out, Condition{Rule: a.Rule, Target: a.Target, Available: true})
		}
	}
	return out
}
