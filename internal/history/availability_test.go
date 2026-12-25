package history

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"localops/internal/store"
)

func TestAvailabilityAuditsOnlyStateTransitionsWithoutDetails(t *testing.T) {
	var events []store.Event
	reporter := NewAvailability(func(_ context.Context, event store.Event) error { events = append(events, event); return nil })
	for _, available := range []bool{false, false, true, true, false} {
		if err := reporter.Observe(context.Background(), "docker", available); err != nil {
			t.Fatal(err)
		}
	}
	if len(events) != 3 || events[0].Type != "module_error" || events[0].Outcome != "unavailable" || events[1].Type != "module_recovered" || events[2].Type != "module_error" {
		t.Fatalf("events = %+v", events)
	}
	for _, event := range events {
		if event.Module != "docker" || event.Target != "" {
			t.Fatalf("sensitive event = %+v", event)
		}
	}
}

func TestAvailabilityEventsPersistInStore(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(dir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	reporter := NewAvailability(db.RecordEvent)
	if err := reporter.Observe(context.Background(), "services", false); err != nil {
		t.Fatal(err)
	}
	if err := reporter.Observe(context.Background(), "services", true); err != nil {
		t.Fatal(err)
	}
	events, err := db.Events(context.Background(), "services", 10)
	if err != nil || len(events) != 2 || events[0].Type != "module_recovered" {
		t.Fatalf("events = %+v %v", events, err)
	}
}
