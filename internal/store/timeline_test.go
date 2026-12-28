package store

import (
	"context"
	"localops/internal/observability"
	"path/filepath"
	"testing"
	"time"
)

func TestTimelineIsBoundedAndExcludesAuditEvents(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "state", "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	at := time.Now().UTC()
	if err := s.RecordEvent(ctx, Event{At: at, Type: "action_request", Module: "docker", Outcome: "requested"}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordChanges(ctx, at, []observability.Change{{Type: "service_change", Module: "services", Outcome: "failed", Target: "user/demo.service"}, {Type: "container_change", Module: "docker", Outcome: "restarted", Target: "abc"}}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Timeline(ctx, at.Add(-time.Minute), 10)
	if err != nil || len(got) != 2 {
		t.Fatalf("timeline: %+v %v", got, err)
	}
	if _, err := s.Timeline(ctx, at, 1001); err == nil {
		t.Fatal("unbounded query")
	}
}
