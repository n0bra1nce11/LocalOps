package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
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
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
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
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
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
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if _, err := Parse([]string{"-state-dir", "relative/path"}); err == nil {
		t.Fatal("relative state directory accepted")
	}
}

func TestTOMLConfigLoadsAndCLIOverrides(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("listen = '127.0.0.1:9999'\ncollection_interval = '5s'\nhistory_retention = '48h'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse([]string{"-config", path, "-interval", "3s"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != "127.0.0.1:9999" || cfg.CollectionInterval != 3*time.Second || cfg.HistoryRetention != 48*time.Hour || cfg.ConfigPath != path {
		t.Fatalf("config = %+v", cfg)
	}
}

func TestTOMLConfigRejectsUnknownUnsafeAndReadableFiles(t *testing.T) {
	for _, content := range []string{"unknown = true\n", "listen = '0.0.0.0:9876'\n", "collection_interval = '100ms'\n"} {
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Parse([]string{"-config", path}); err == nil {
			t.Fatalf("accepted %q", content)
		}
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("listen = '127.0.0.1:9876'\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse([]string{"-config", path}); err == nil {
		t.Fatal("accepted world-readable config")
	}
}

func TestSavePreferencesProtectsFileAndRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "localops", "config.toml")
	p := Preferences{Listen: "127.0.0.1:8123", CollectionInterval: "5s", HistoryRetention: "48h"}
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("file mode = %v", info.Mode().Perm())
	}
	dir, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if dir.Mode().Perm() != 0700 {
		t.Fatalf("dir mode = %v", dir.Mode().Perm())
	}
	cfg, err := Parse([]string{"-config", path})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != p.Listen || cfg.CollectionInterval != 5*time.Second || cfg.HistoryRetention != 48*time.Hour {
		t.Fatalf("config = %+v", cfg)
	}
}

func TestSaveRejectsUnsafeValuesAndSymlink(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	for _, p := range []Preferences{
		{Listen: "0.0.0.0:9876", CollectionInterval: "2s", HistoryRetention: "168h"},
		{Listen: "127.0.0.1:9876", CollectionInterval: "100ms", HistoryRetention: "168h"},
		{Listen: "127.0.0.1:9876", CollectionInterval: "2s", HistoryRetention: "0h"},
	} {
		if err := Save(path, p); err == nil {
			t.Fatalf("accepted %+v", p)
		}
	}
	target := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(target, []byte("safe"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, Preferences{Listen: "127.0.0.1:9876", CollectionInterval: "2s", HistoryRetention: "168h"}); err == nil {
		t.Fatal("accepted symlink")
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "safe" {
		t.Fatalf("target changed: %s %v", data, err)
	}
}

func TestSettingsViewReportsPendingRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "localops", "config.toml")
	active := Config{Listen: "127.0.0.1:9876", CollectionInterval: 2 * time.Second, HistoryRetention: 7 * 24 * time.Hour, ConfigPath: path}
	view, err := View(active)
	if err != nil || view.RestartRequired {
		t.Fatalf("initial view = %+v %v", view, err)
	}
	if err := Save(path, Preferences{Listen: "127.0.0.1:8123", CollectionInterval: "5s", HistoryRetention: "48h"}); err != nil {
		t.Fatal(err)
	}
	view, err = View(active)
	if err != nil {
		t.Fatal(err)
	}
	if !view.RestartRequired || view.Active.Listen != "127.0.0.1:9876" || view.Saved.Listen != "127.0.0.1:8123" {
		t.Fatalf("pending view = %+v", view)
	}
}

func TestDashboardNavigationPreferencesValidationAndPersistence(t *testing.T) {
	p := Preferences{Listen: "127.0.0.1:9876", CollectionInterval: "2s", HistoryRetention: "168h", DashboardLanding: "System", HiddenModules: "Docker,Services"}
	if err := ValidatePreferences(p); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Preferences{
		{Listen: p.Listen, CollectionInterval: p.CollectionInterval, HistoryRetention: p.HistoryRetention, DashboardLanding: "Unknown"},
		{Listen: p.Listen, CollectionInterval: p.CollectionInterval, HistoryRetention: p.HistoryRetention, DashboardLanding: "Docker", HiddenModules: "Docker"},
		{Listen: p.Listen, CollectionInterval: p.CollectionInterval, HistoryRetention: p.HistoryRetention, HiddenModules: "Docker,Docker"},
		{Listen: p.Listen, CollectionInterval: p.CollectionInterval, HistoryRetention: p.HistoryRetention, HiddenModules: "Overview"},
	} {
		if err := ValidatePreferences(bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.toml")
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse([]string{"-config", path})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DashboardLanding != "System" || cfg.HiddenModules != "Docker,Services" {
		t.Fatalf("parsed %+v", cfg)
	}
	reset := p
	reset.DashboardLanding = "Overview"
	reset.HiddenModules = ""
	if err := Save(path, reset); err != nil {
		t.Fatal(err)
	}
	view, err := View(cfg)
	if err != nil || view.Saved.DashboardLanding != "Overview" || view.Saved.HiddenModules != "" || !view.RestartRequired {
		t.Fatalf("reset view = %+v %v", view, err)
	}
}

func TestDisabledModulePreferenceRejectsCoreModulesAndPersists(t *testing.T) {
	p := Preferences{Listen: "127.0.0.1:9876", CollectionInterval: "2s", HistoryRetention: "168h", DisabledModules: "Docker,Network"}
	if err := ValidatePreferences(p); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"Overview", "System", "Activity", "Settings", "Docker,Docker", "Unknown"} {
		bad := p
		bad.DisabledModules = value
		if err := ValidatePreferences(bad); err == nil {
			t.Fatalf("accepted %q", value)
		}
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.toml")
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse([]string{"-config", path})
	if err != nil || cfg.DisabledModules != "Docker,Network" {
		t.Fatalf("config = %+v %v", cfg, err)
	}
}

func TestProcessAllowlistLoadsAndSurvivesSettingsSave(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "localops", "config.toml")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("process_termination_allowlist = ['vite']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse([]string{"-config", path})
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.ProcessTerminationAllowlist) != 1 || cfg.ProcessTerminationAllowlist[0] != "vite" {
		t.Fatalf("allowlist = %+v", cfg.ProcessTerminationAllowlist)
	}
	if err := Save(path, Preferences{Listen: "127.0.0.1:9876", CollectionInterval: "3s", HistoryRetention: "48h"}); err != nil {
		t.Fatal(err)
	}
	cfg, err = Parse([]string{"-config", path})
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.ProcessTerminationAllowlist) != 1 || cfg.ProcessTerminationAllowlist[0] != "vite" {
		t.Fatalf("allowlist after save = %+v", cfg.ProcessTerminationAllowlist)
	}
}

func TestProcessAllowlistRejectsProtectedInfrastructureNames(t *testing.T) {
	for _, name := range []string{"systemd", "systemd-journal", "dbus-broker", "dockerd", "localops"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte("process_termination_allowlist = ['"+name+"']\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := Parse([]string{"-config", path}); err == nil {
				t.Fatal("protected process allowed in configuration")
			}
		})
	}
}

func TestDockerAllowlistLoadsAndSurvivesSettingsSave(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	path := filepath.Join(t.TempDir(), "localops", "config.toml")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("docker_lifecycle_allowlist = ['"+id+"']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse([]string{"-config", path})
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.DockerLifecycleAllowlist) != 1 || cfg.DockerLifecycleAllowlist[0] != id {
		t.Fatalf("allowlist = %+v", cfg.DockerLifecycleAllowlist)
	}
	if err := Save(path, Preferences{Listen: "127.0.0.1:9876", CollectionInterval: "2s", HistoryRetention: "168h"}); err != nil {
		t.Fatal(err)
	}
	cfg, err = Parse([]string{"-config", path})
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.DockerLifecycleAllowlist) != 1 || cfg.DockerLifecycleAllowlist[0] != id {
		t.Fatalf("saved allowlist = %+v", cfg.DockerLifecycleAllowlist)
	}
	if err := os.WriteFile(path, []byte("docker_lifecycle_allowlist = ['short']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse([]string{"-config", path}); err == nil {
		t.Fatal("invalid Docker ID accepted")
	}
}

func TestServiceAllowlistLoadsRejectsUnsafeEntriesAndSurvivesSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "localops", "config.toml")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("service_lifecycle_allowlist = ['user:demo.service']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse([]string{"-config", path})
	if err != nil || len(cfg.ServiceLifecycleAllowlist) != 1 || cfg.ServiceLifecycleAllowlist[0] != "user:demo.service" {
		t.Fatalf("config=%+v err=%v", cfg, err)
	}
	if err := Save(path, Preferences{Listen: "127.0.0.1:9876", CollectionInterval: "2s", HistoryRetention: "168h"}); err != nil {
		t.Fatal(err)
	}
	cfg, err = Parse([]string{"-config", path})
	if err != nil || len(cfg.ServiceLifecycleAllowlist) != 1 {
		t.Fatalf("saved config=%+v err=%v", cfg, err)
	}
	for _, value := range []string{"system:dbus.service", "user:../demo.service", "user:demo.service', 'user:demo.service"} {
		if err := os.WriteFile(path, []byte("service_lifecycle_allowlist = ['"+value+"']\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Parse([]string{"-config", path}); err == nil {
			t.Fatalf("accepted %q", value)
		}
	}
}
