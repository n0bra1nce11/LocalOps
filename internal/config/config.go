package config

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Config struct {
	Listen             string
	StateDir           string
	CollectionInterval time.Duration
	HistoryRetention   time.Duration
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
	fs.StringVar(&cfg.Listen, "listen", "127.0.0.1:9876", "local listen address")
	fs.StringVar(&cfg.StateDir, "state-dir", filepath.Join(stateBase, "localops"), "application state directory")
	fs.DurationVar(&cfg.CollectionInterval, "interval", 2*time.Second, "metric collection interval")
	fs.DurationVar(&cfg.HistoryRetention, "retention", 7*24*time.Hour, "history retention")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if len(fs.Args()) != 0 {
		return Config{}, errors.New("unexpected positional arguments")
	}
	host, portText, err := net.SplitHostPort(cfg.Listen)
	if err != nil {
		return Config{}, fmt.Errorf("listen: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return Config{}, errors.New("listen must be a numeric loopback address")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, errors.New("listen port must be 1..65535")
	}
	if cfg.CollectionInterval < time.Second || cfg.CollectionInterval > time.Minute {
		return Config{}, errors.New("interval must be 1s..1m")
	}
	if cfg.HistoryRetention < time.Hour || cfg.HistoryRetention > 30*24*time.Hour {
		return Config{}, errors.New("retention must be 1h..720h")
	}
	if !filepath.IsAbs(cfg.StateDir) {
		return Config{}, errors.New("state directory must be absolute")
	}
	return cfg, nil
}
