package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"localops/internal/observability"
)

func TestAlertRulesAndEpisodesPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "db.sqlite")
	ctx := context.Background()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := s.LoadAlertRules(ctx)
	if err != nil || rules.DiskHigh || rules.Desktop {
		t.Fatalf("default: %+v %v", rules, err)
	}
	rules = observability.AlertRules{DiskHigh: true, ServiceFailed: true, ContainerUnhealthy: true, Desktop: true}
	if err := s.SaveAlertRules(ctx, rules); err != nil {
		t.Fatal(err)
	}
	alert := observability.Alert{Rule: "disk_high", Target: "/", State: "firing"}
	if err := s.SaveAlertTransition(ctx, time.Now(), alert); err != nil {
		t.Fatal(err)
	}
	if err := s.AcknowledgeAlert(ctx, "disk_high", "/"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	got, err := s.LoadAlertRules(ctx)
	if err != nil || got != rules {
		t.Fatalf("rules: %+v %v", got, err)
	}
	active, err := s.ActiveAlerts(ctx)
	if err != nil || len(active) != 1 || !active[0].Acknowledged {
		t.Fatalf("active: %+v %v", active, err)
	}
	if err := s.SaveAlertTransition(ctx, time.Now(), observability.Alert{Rule: "disk_high", Target: "/", State: "resolved"}); err != nil {
		t.Fatal(err)
	}
	active, err = s.ActiveAlerts(ctx)
	if err != nil || len(active) != 0 {
		t.Fatalf("resolved: %+v %v", active, err)
	}
}

func TestDisabledRuleRemovesPersistedEpisode(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "state", "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.SaveAlertTransition(ctx, time.Now(), observability.Alert{Rule: "service_failed", Target: "user/demo.service", State: "firing"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveAlertRules(ctx, observability.AlertRules{}); err != nil {
		t.Fatal(err)
	}
	active, err := s.ActiveAlerts(ctx)
	if err != nil || len(active) != 0 {
		t.Fatalf("disabled episode: %+v %v", active, err)
	}
}
