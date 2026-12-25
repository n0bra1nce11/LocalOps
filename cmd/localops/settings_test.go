package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"localops/internal/config"
	"localops/internal/store"
)

func TestWriteSettingsPersistsAndAudits(t *testing.T) {
	root := t.TempDir()
	stateDir := filepath.Join(root, "state")
	configDir := filepath.Join(root, "config")
	if err := os.Mkdir(stateDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(stateDir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Config{Listen: "127.0.0.1:9876", CollectionInterval: 2 * time.Second, HistoryRetention: 7 * 24 * time.Hour, ConfigPath: filepath.Join(configDir, "config.toml")}
	view, err := writeSettings(context.Background(), cfg, db, config.Preferences{Listen: "127.0.0.1:8123", CollectionInterval: "3s", HistoryRetention: "48h"})
	if err != nil {
		t.Fatal(err)
	}
	if !view.RestartRequired || view.Saved.Listen != "127.0.0.1:8123" {
		t.Fatalf("view = %+v", view)
	}
	events, err := db.Events(context.Background(), "settings", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Type != "config_change" || events[0].Outcome != "saved" || events[1].Outcome != "requested" {
		t.Fatalf("events = %+v", events)
	}
}

func TestConfigOutcomeAuditUsesLiveContextAfterClientCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	writer := eventWriterFunc(func(auditCtx context.Context, event store.Event) error {
		called = true
		if ctx.Err() == nil || auditCtx.Err() != nil || event.Outcome != "saved" {
			t.Fatalf("outcome audit used canceled context or wrong event: %+v, %v", event, auditCtx.Err())
		}
		return nil
	})
	if err := recordConfigOutcome(writer, "saved"); err != nil || !called {
		t.Fatalf("outcome audit: called=%v err=%v", called, err)
	}
}

func TestWriteSettingsAuditsSavedFileAfterClientCancellation(t *testing.T) {
	configDir := filepath.Join(t.TempDir(), "config")
	if err := os.Mkdir(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Listen: "127.0.0.1:9876", CollectionInterval: 2 * time.Second, HistoryRetention: 7 * 24 * time.Hour, ConfigPath: filepath.Join(configDir, "config.toml")}
	prefs := config.Preferences{Listen: "127.0.0.1:8123", CollectionInterval: "3s", HistoryRetention: "48h"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var events []store.Event
	writer := eventWriterFunc(func(auditCtx context.Context, event store.Event) error {
		if err := auditCtx.Err(); err != nil {
			return err
		}
		events = append(events, event)
		return nil
	})
	view, err := writeSettingsWithSave(ctx, cfg, writer, prefs, func(path string, values config.Preferences) error {
		if err := config.Save(path, values); err != nil {
			return err
		}
		cancel() // A client disconnects after the file is saved.
		return nil
	})
	if err != nil || view.Saved.Listen != prefs.Listen {
		t.Fatalf("view=%+v err=%v", view, err)
	}
	if _, err := os.Stat(cfg.ConfigPath); err != nil {
		t.Fatalf("saved settings file missing: %v", err)
	}
	if len(events) != 2 || events[0].Outcome != "requested" || events[1].Outcome != "saved" {
		t.Fatalf("saved outcome not recorded: %+v", events)
	}
}

type eventWriterFunc func(context.Context, store.Event) error

func (f eventWriterFunc) RecordEvent(ctx context.Context, event store.Event) error {
	return f(ctx, event)
}
