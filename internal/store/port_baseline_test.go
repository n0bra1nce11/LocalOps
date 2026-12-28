package store

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"localops/internal/observability"
)

func TestPortBaselinePersistsIncludingApprovedEmptyBaseline(t *testing.T) {
	path := privatePortStorePath(t)
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, configured, err := db.LoadPortBaseline(ctx); err != nil || configured {
		t.Fatalf("initial baseline: configured=%v err=%v", configured, err)
	}
	entry := observability.PortBinding{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 8080, Binding: "non_loopback"}
	if err := db.SavePortBaseline(ctx, time.Now(), []observability.PortBinding{entry, entry}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if got, configured, err := db.LoadPortBaseline(ctx); err != nil || !configured || !reflect.DeepEqual(got, []observability.PortBinding{entry}) {
		t.Fatalf("reopened baseline: %+v configured=%v err=%v", got, configured, err)
	}
	if err := db.SavePortBaseline(ctx, time.Now(), nil); err != nil {
		t.Fatal(err)
	}
	if got, configured, err := db.LoadPortBaseline(ctx); err != nil || !configured || len(got) != 0 {
		t.Fatalf("empty approved baseline: %+v configured=%v err=%v", got, configured, err)
	}
}

func TestInvalidPortBaselineDoesNotReplacePreviousValue(t *testing.T) {
	db, err := Open(privatePortStorePath(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	entry := observability.PortBinding{Protocol: "tcp", Family: "ipv4", Address: "127.0.0.1", Port: 9876, Binding: "loopback"}
	if err := db.SavePortBaseline(ctx, time.Now(), []observability.PortBinding{entry}); err != nil {
		t.Fatal(err)
	}
	bad := observability.PortBinding{Protocol: "tcp", Family: "ipv4", Address: "0.0.0.0", Port: 9000, Binding: "loopback"}
	if err := db.SavePortBaseline(ctx, time.Now(), []observability.PortBinding{bad}); err == nil {
		t.Fatal("invalid binding accepted")
	}
	if got, configured, err := db.LoadPortBaseline(ctx); err != nil || !configured || !reflect.DeepEqual(got, []observability.PortBinding{entry}) {
		t.Fatalf("previous baseline changed: %+v configured=%v err=%v", got, configured, err)
	}
}

func TestPortTransitionEventRespectsRetention(t *testing.T) {
	db, err := Open(privatePortStorePath(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	old := time.Now().UTC().Add(-8 * 24 * time.Hour)
	if err := db.RecordEvent(ctx, Event{At: old, Type: "port_new", Module: "ports", Outcome: "observed", Target: "tcp|ipv4|0.0.0.0|8080"}); err != nil {
		t.Fatal(err)
	}
	if err := db.Prune(ctx, old.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got, err := db.Events(ctx, "ports", 10); err != nil || len(got) != 0 {
		t.Fatalf("expired transition remains: %+v err=%v", got, err)
	}
}

func privatePortStorePath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "history.db")
}
