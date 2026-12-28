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

func TestAlertNotificationCooldownPersistsAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "db.sqlite")
	ctx := context.Background()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC()
	allowed, err := s.PermitAlertNotice(ctx, at, "service_failed", "user/demo.service", 10*time.Minute)
	if err != nil || !allowed {
		t.Fatalf("initial permit=%v %v", allowed, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	allowed, err = s.PermitAlertNotice(ctx, at.Add(time.Minute), "service_failed", "user/demo.service", 10*time.Minute)
	if err != nil || allowed {
		t.Fatalf("duplicate permit=%v %v", allowed, err)
	}
	allowed, err = s.PermitAlertNotice(ctx, at.Add(11*time.Minute), "service_failed", "user/demo.service", 10*time.Minute)
	if err != nil || !allowed {
		t.Fatalf("expired permit=%v %v", allowed, err)
	}
}

func TestPruneRemovesExpiredNoticeCooldown(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "state", "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	at := time.Now().UTC()
	if allowed, err := s.PermitAlertNotice(ctx, at, "disk_high", "/", 10*time.Minute); err != nil || !allowed {
		t.Fatalf("first permit %v %v", allowed, err)
	}
	if err := s.Prune(ctx, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if allowed, err := s.PermitAlertNotice(ctx, at.Add(2*time.Minute), "disk_high", "/", 10*time.Minute); err != nil || !allowed {
		t.Fatalf("pruned permit %v %v", allowed, err)
	}
}
