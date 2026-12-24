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
