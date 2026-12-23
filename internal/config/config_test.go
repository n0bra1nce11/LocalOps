package config

import (
	"path/filepath"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	cfg, err := Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != "127.0.0.1:9876" {
		t.Fatalf("listen = %q", cfg.Listen)
	}
	if cfg.CollectionInterval != 2*time.Second {
		t.Fatalf("interval = %v", cfg.CollectionInterval)
	}
	if cfg.HistoryRetention != 7*24*time.Hour {
		t.Fatalf("retention = %v", cfg.HistoryRetention)
	}
}

func TestRejectsUnsafeConfiguration(t *testing.T) {
	cases := [][]string{
		{"-listen", "0.0.0.0:9876"},
		{"-listen", "[::]:9876"},
		{"-listen", "localhost:9876"},
		{"-listen", "127.0.0.1:0"},
		{"-listen", "127.0.0.1:65536"},
		{"-interval", "0s"},
		{"-interval", "100ms"},
		{"-retention", "0h"},
	}
	for _, args := range cases {
		if _, err := Parse(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestAcceptsLoopbackPortAndBoundedDurations(t *testing.T) {
	cfg, err := Parse([]string{"-listen", "[::1]:8123", "-interval", "5s", "-retention", "48h", "-state-dir", filepath.Join(t.TempDir(), "state")})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != "[::1]:8123" || cfg.CollectionInterval != 5*time.Second || cfg.HistoryRetention != 48*time.Hour {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if !filepath.IsAbs(cfg.StateDir) {
		t.Fatal("state dir is not absolute")
	}
}

func TestRejectsRelativeStateDirectory(t *testing.T) {
	if _, err := Parse([]string{"-state-dir", "relative/path"}); err == nil {
		t.Fatal("relative state directory accepted")
	}
}
