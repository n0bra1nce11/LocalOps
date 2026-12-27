package config

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"localops/internal/management"
)

type Config struct {
	Listen                      string
	StateDir                    string
	CollectionInterval          time.Duration
	HistoryRetention            time.Duration
	DashboardLanding            string
	HiddenModules               string
	DisabledModules             string
	ConfigPath                  string
	ProcessTerminationAllowlist []string
	DockerLifecycleAllowlist    []string
	ServiceLifecycleAllowlist   []string
}

type Preferences struct {
	Listen             string `json:"listen" toml:"listen"`
	CollectionInterval string `json:"collection_interval" toml:"collection_interval"`
	HistoryRetention   string `json:"history_retention" toml:"history_retention"`
	DashboardLanding   string `json:"dashboard_landing" toml:"dashboard_landing"`
	HiddenModules      string `json:"hidden_modules" toml:"hidden_modules"`
	DisabledModules    string `json:"disabled_modules" toml:"disabled_modules"`
}

type SettingsView struct {
	Active                            Preferences `json:"active"`
	Saved                             Preferences `json:"saved"`
	RestartRequired                   bool        `json:"restart_required"`
	ActiveProcessTerminationAllowlist []string    `json:"active_process_termination_allowlist"`
	ActiveDockerLifecycleAllowlist    []string    `json:"active_docker_lifecycle_allowlist"`
	ActiveServiceLifecycleAllowlist   []string    `json:"active_service_lifecycle_allowlist"`
}

func View(cfg Config) (SettingsView, error) {
	active := cfg.Preferences()
	saved := active
	file, err := readFile(cfg.ConfigPath)
	if err != nil {
		return SettingsView{}, err
	}
	if file.Listen != "" {
		saved.Listen = file.Listen
	}
	if file.CollectionInterval != "" {
		saved.CollectionInterval = file.CollectionInterval
	}
	if file.HistoryRetention != "" {
		saved.HistoryRetention = file.HistoryRetention
	}
	if file.DashboardLanding != "" {
		saved.DashboardLanding = file.DashboardLanding
	} else if active.DashboardLanding != "" {
		saved.DashboardLanding = "Overview"
	}
	saved.HiddenModules = file.HiddenModules
	saved.DisabledModules = file.DisabledModules
	if err := ValidatePreferences(saved); err != nil {
		return SettingsView{}, err
	}
	interval, _ := time.ParseDuration(saved.CollectionInterval)
	retention, _ := time.ParseDuration(saved.HistoryRetention)
	saved.CollectionInterval = interval.String()
	saved.HistoryRetention = retention.String()
	allowlist := append([]string{}, cfg.ProcessTerminationAllowlist...)
	dockerAllowlist := append([]string{}, cfg.DockerLifecycleAllowlist...)
	serviceAllowlist := append([]string{}, cfg.ServiceLifecycleAllowlist...)
	return SettingsView{Active: active, Saved: saved, RestartRequired: active != saved, ActiveProcessTerminationAllowlist: allowlist, ActiveDockerLifecycleAllowlist: dockerAllowlist, ActiveServiceLifecycleAllowlist: serviceAllowlist}, nil
}

func (c Config) Preferences() Preferences {
	return Preferences{Listen: c.Listen, CollectionInterval: c.CollectionInterval.String(), HistoryRetention: c.HistoryRetention.String(), DashboardLanding: c.DashboardLanding, HiddenModules: c.HiddenModules, DisabledModules: c.DisabledModules}
}

func Parse(args []string) (Config, error) {
	fs := flag.NewFlagSet("localops", flag.ContinueOnError)
	var cfg Config
	stateBase := os.Getenv("XDG_STATE_HOME")
	if stateBase == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Config{}, err
		}
		stateBase = filepath.Join(home, ".local", "state")
	}
	configBase := os.Getenv("XDG_CONFIG_HOME")
	if configBase == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Config{}, err
		}
		configBase = filepath.Join(home, ".config")
	}
	fs.StringVar(&cfg.Listen, "listen", "127.0.0.1:9876", "local listen address")
	fs.StringVar(&cfg.StateDir, "state-dir", filepath.Join(stateBase, "localops"), "application state directory")
	fs.StringVar(&cfg.ConfigPath, "config", filepath.Join(configBase, "localops", "config.toml"), "TOML configuration file")
	fs.DurationVar(&cfg.CollectionInterval, "interval", 2*time.Second, "metric collection interval")
	fs.DurationVar(&cfg.HistoryRetention, "retention", 7*24*time.Hour, "history retention")
	cfg.DashboardLanding = "Overview"
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if len(fs.Args()) != 0 {
		return Config{}, errors.New("unexpected positional arguments")
	}
	if !filepath.IsAbs(cfg.ConfigPath) {
		return Config{}, errors.New("config path must be absolute")
	}
	configured, err := readFile(cfg.ConfigPath)
	if err != nil {
		return Config{}, err
	}
	cfg.ProcessTerminationAllowlist = configured.ProcessTerminationAllowlist
	cfg.DockerLifecycleAllowlist = configured.DockerLifecycleAllowlist
	cfg.ServiceLifecycleAllowlist = configured.ServiceLifecycleAllowlist
	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { visited[f.Name] = true })
	if configured.Listen != "" && !visited["listen"] {
		cfg.Listen = configured.Listen
	}
	if configured.CollectionInterval != "" && !visited["interval"] {
		cfg.CollectionInterval, err = time.ParseDuration(configured.CollectionInterval)
		if err != nil {
			return Config{}, fmt.Errorf("invalid collection_interval: %w", err)
		}
	}
	if configured.HistoryRetention != "" && !visited["retention"] {
		cfg.HistoryRetention, err = time.ParseDuration(configured.HistoryRetention)
		if err != nil {
			return Config{}, fmt.Errorf("invalid history_retention: %w", err)
		}
	}
	if configured.DashboardLanding != "" {
		cfg.DashboardLanding = configured.DashboardLanding
	}
	cfg.HiddenModules = configured.HiddenModules
	cfg.DisabledModules = configured.DisabledModules
	if err := validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func validate(cfg Config) error {
	if err := validateDashboard(cfg.DashboardLanding, cfg.HiddenModules, cfg.DisabledModules); err != nil {
		return err
	}
	if len(cfg.ServiceLifecycleAllowlist) > 64 {
		return errors.New("too many service allowlist entries")
	}
	serviceEntries := map[string]bool{}
	for _, entry := range cfg.ServiceLifecycleAllowlist {
		parts := strings.SplitN(entry, ":", 2)
		if len(parts) != 2 || (parts[0] != "user" && parts[0] != "system") || !serviceNamePattern.MatchString(parts[1]) || serviceEntries[entry] || protectedServiceName(parts[1]) {
			return errors.New("invalid service allowlist entry")
		}
		serviceEntries[entry] = true
	}
	if len(cfg.DockerLifecycleAllowlist) > 64 {
		return errors.New("too many Docker allowlist entries")
	}
	dockerIDs := map[string]bool{}
	for _, id := range cfg.DockerLifecycleAllowlist {
		if !validDockerID(id) || dockerIDs[id] {
			return errors.New("invalid Docker allowlist entry")
		}
		dockerIDs[id] = true
	}
	if len(cfg.ProcessTerminationAllowlist) > 64 {
		return errors.New("too many process allowlist entries")
	}
	seen := map[string]bool{}
	for _, name := range cfg.ProcessTerminationAllowlist {
		if name == "" || len(name) > 128 || strings.ContainsAny(name, "/\r\n\x00") || seen[name] || management.ProtectedProcessName(name) {
			return errors.New("invalid process allowlist entry")
		}
		seen[name] = true
	}
	host, portText, err := net.SplitHostPort(cfg.Listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("listen must be a numeric loopback address")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("listen port must be 1..65535")
	}
	if cfg.CollectionInterval < time.Second || cfg.CollectionInterval > time.Minute {
		return errors.New("interval must be 1s..1m")
	}
	if cfg.HistoryRetention < time.Hour || cfg.HistoryRetention > 30*24*time.Hour {
		return errors.New("retention must be 1h..720h")
	}
	if !filepath.IsAbs(cfg.StateDir) {
		return errors.New("state directory must be absolute")
	}
	return nil
}

var serviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.@:-]{1,128}\.service$`)

func protectedServiceName(name string) bool {
	lower := strings.ToLower(name)
	for _, prefix := range []string{"systemd-", "dbus", "polkit", "ssh.", "sshd.", "networkmanager", "networking.", "docker.", "containerd.", "localops.", "display-manager.", "gdm.", "lightdm.", "sddm.", "getty@", "user@", "login."} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func validDockerID(id string) bool {
	if len(id) != 64 {
		return false
	}
	for _, char := range id {
		if !(char >= '0' && char <= '9') && !(char >= 'a' && char <= 'f') {
			return false
		}
	}
	return true
}

func ValidatePreferences(p Preferences) error {
	if err := validateDashboard(p.DashboardLanding, p.HiddenModules, p.DisabledModules); err != nil {
		return err
	}
	interval, err := time.ParseDuration(p.CollectionInterval)
	if err != nil {
		return fmt.Errorf("invalid collection_interval: %w", err)
	}
	retention, err := time.ParseDuration(p.HistoryRetention)
	if err != nil {
		return fmt.Errorf("invalid history_retention: %w", err)
	}
	return validate(Config{Listen: p.Listen, CollectionInterval: interval, HistoryRetention: retention, StateDir: "/", DashboardLanding: p.DashboardLanding, HiddenModules: p.HiddenModules, DisabledModules: p.DisabledModules})
}

func validateDashboard(page, hidden, disabled string) error {
	landing := page
	if landing == "" {
		landing = "Overview"
	}
	if !validDashboardPage(landing) {
		return errors.New("invalid dashboard landing page")
	}
	if hidden != "" {
		seen := map[string]bool{}
		for _, module := range strings.Split(hidden, ",") {
			if module == "Overview" || module == "Settings" || !validDashboardPage(module) || seen[module] || module == landing {
				return errors.New("invalid hidden module")
			}
			seen[module] = true
		}
	}
	if disabled != "" {
		seen := map[string]bool{}
		for _, module := range strings.Split(disabled, ",") {
			if !validOptionalModule(module) || seen[module] || module == landing {
				return errors.New("invalid disabled module")
			}
			seen[module] = true
		}
	}
	return nil
}

func validOptionalModule(name string) bool {
	switch name {
	case "Ports", "Processes", "Docker", "Services", "Storage", "Network":
		return true
	default:
		return false
	}
}

func validDashboardPage(page string) bool {
	switch page {
	case "Overview", "System", "Ports", "Processes", "Docker", "Services", "Storage", "Network", "Activity", "Settings":
		return true
	default:
		return false
	}
}

func Save(path string, p Preferences) error {
	if !filepath.IsAbs(path) {
		return errors.New("config path must be absolute")
	}
	if err := ValidatePreferences(p); err != nil {
		return err
	}
	previous, err := readFile(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("config directory must be owner-only")
	}
	if existing, err := os.Lstat(path); err == nil {
		if !existing.Mode().IsRegular() || existing.Mode().Perm()&0077 != 0 {
			return errors.New("config file must be regular and owner-only")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	file, err := os.CreateTemp(dir, ".config-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := toml.NewEncoder(file).Encode(fileConfig{Listen: p.Listen, CollectionInterval: p.CollectionInterval, HistoryRetention: p.HistoryRetention, DashboardLanding: p.DashboardLanding, HiddenModules: p.HiddenModules, DisabledModules: p.DisabledModules, ProcessTerminationAllowlist: previous.ProcessTerminationAllowlist, DockerLifecycleAllowlist: previous.DockerLifecycleAllowlist, ServiceLifecycleAllowlist: previous.ServiceLifecycleAllowlist}); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return err
	}
	if directory, err := os.Open(dir); err == nil {
		defer directory.Close()
		return directory.Sync()
	}
	return nil
}

type fileConfig struct {
	Listen                      string   `toml:"listen"`
	CollectionInterval          string   `toml:"collection_interval"`
	HistoryRetention            string   `toml:"history_retention"`
	DashboardLanding            string   `toml:"dashboard_landing"`
	HiddenModules               string   `toml:"hidden_modules"`
	DisabledModules             string   `toml:"disabled_modules"`
	ProcessTerminationAllowlist []string `toml:"process_termination_allowlist"`
	DockerLifecycleAllowlist    []string `toml:"docker_lifecycle_allowlist"`
	ServiceLifecycleAllowlist   []string `toml:"service_lifecycle_allowlist"`
}

func readFile(path string) (fileConfig, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fileConfig{}, nil
	}
	if err != nil {
		return fileConfig{}, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return fileConfig{}, errors.New("config file must be regular and owner-only")
	}
	if info.Size() > 65536 {
		return fileConfig{}, errors.New("config file too large")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fileConfig{}, err
	}
	var cfg fileConfig
	meta, err := toml.Decode(string(data), &cfg)
	if err != nil {
		return fileConfig{}, err
	}
	if len(meta.Undecoded()) > 0 {
		return fileConfig{}, fmt.Errorf("unknown config key: %s", meta.Undecoded()[0])
	}
	return cfg, nil
}
