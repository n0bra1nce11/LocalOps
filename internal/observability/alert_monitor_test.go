package observability

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAlertMonitorRetriesFailedPersistenceAndDeduplicatesNotification(t *testing.T) {
	calls := 0
	notices := 0
	clock := time.Now()
	m := &AlertMonitor{Engine: NewAlertEngine(), Save: func(context.Context, time.Time, Alert) error {
		calls++
		if calls == 1 {
			return errors.New("db")
		}
		return nil
	}, Notify: func(context.Context, Alert) error { notices++; return nil }, Now: func() time.Time { return clock }}
	bad := []Condition{{Rule: "service_failed", Target: "user/demo.service", Available: true, Firing: true}}
	if err := m.Tick(context.Background(), bad); err != nil {
		t.Fatal(err)
	}
	if err := m.Tick(context.Background(), bad); err == nil {
		t.Fatal("missing failure")
	}
	if len(m.Engine.Active()) != 0 {
		t.Fatal("unpersisted alert active")
	}
	if err := m.Tick(context.Background(), bad); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || notices != 1 {
		t.Fatalf("calls=%d notices=%d", calls, notices)
	}
	if err := m.Tick(context.Background(), bad); err != nil || notices != 1 {
		t.Fatalf("duplicate notice: %v %d", err, notices)
	}
}

func TestAlertMonitorSuppressesFlappingDesktopNotices(t *testing.T) {
	now := time.Now()
	notices := 0
	m := &AlertMonitor{Engine: NewAlertEngine(), Save: func(context.Context, time.Time, Alert) error { return nil }, Notify: func(context.Context, Alert) error { notices++; return nil }, Now: func() time.Time { return now }}
	bad := []Condition{{Rule: "service_failed", Target: "user/demo.service", Available: true, Firing: true}}
	good := []Condition{{Rule: "service_failed", Target: "user/demo.service", Available: true}}
	for i := 0; i < 2; i++ {
		if err := m.Tick(context.Background(), bad); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := m.Tick(context.Background(), good); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := m.Tick(context.Background(), bad); err != nil {
			t.Fatal(err)
		}
	}
	if notices != 1 {
		t.Fatalf("noisy notifications %d", notices)
	}
	now = now.Add(11 * time.Minute)
	for i := 0; i < 2; i++ {
		m.Tick(context.Background(), good)
	}
	for i := 0; i < 2; i++ {
		m.Tick(context.Background(), bad)
	}
	if notices != 2 {
		t.Fatalf("cooldown did not expire: %d", notices)
	}
}

func TestNotificationFailureDoesNotUndoActiveAlert(t *testing.T) {
	m := &AlertMonitor{Engine: NewAlertEngine(), Save: func(context.Context, time.Time, Alert) error { return nil }, Notify: func(context.Context, Alert) error { return errors.New("no session bus") }}
	bad := []Condition{{Rule: "disk_high", Target: "/", Value: 95, Available: true}}
	if err := m.Tick(context.Background(), bad); err != nil {
		t.Fatal(err)
	}
	if err := m.Tick(context.Background(), bad); err != nil {
		t.Fatal(err)
	}
	if len(m.Engine.Active()) != 1 {
		t.Fatal("lost alert after notification failure")
	}
}

func TestAlertMonitorPrunesExpiredCooldownEntries(t *testing.T) {
	now := time.Now()
	m := &AlertMonitor{Engine: NewAlertEngine(), Save: func(context.Context, time.Time, Alert) error { return nil }, Now: func() time.Time { return now }, lastNotice: map[string]time.Time{alertKey("disk_high", "/old"): now.Add(-time.Hour)}}
	if err := m.Tick(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(m.lastNotice) != 0 {
		t.Fatalf("old cooldown entries=%d", len(m.lastNotice))
	}
}

func TestDisabledDesktopDeliveryDoesNotConsumePermit(t *testing.T) {
	permits := 0
	notices := 0
	m := &AlertMonitor{Engine: NewAlertEngine(), Save: func(context.Context, time.Time, Alert) error { return nil }, Enabled: func() bool { return false }, Permit: func(context.Context, time.Time, Alert) (bool, error) { permits++; return true, nil }, Notify: func(context.Context, Alert) error { notices++; return nil }}
	bad := []Condition{{Rule: "disk_high", Target: "/", Value: 95, Available: true}}
	m.Tick(context.Background(), bad)
	m.Tick(context.Background(), bad)
	if permits != 0 || notices != 0 {
		t.Fatalf("off delivery permits=%d notices=%d", permits, notices)
	}
}
func TestDeniedPersistentPermitSuppressesDelivery(t *testing.T) {
	notices := 0
	m := &AlertMonitor{Engine: NewAlertEngine(), Save: func(context.Context, time.Time, Alert) error { return nil }, Permit: func(context.Context, time.Time, Alert) (bool, error) { return false, nil }, Notify: func(context.Context, Alert) error { notices++; return nil }}
	bad := []Condition{{Rule: "disk_high", Target: "/", Value: 95, Available: true}}
	m.Tick(context.Background(), bad)
	m.Tick(context.Background(), bad)
	if notices != 0 || len(m.Engine.Active()) != 1 {
		t.Fatalf("notice=%d active=%d", notices, len(m.Engine.Active()))
	}
}
