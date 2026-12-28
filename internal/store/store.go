package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Store struct{ db *sql.DB }

type MetricSample struct {
	At              time.Time `json:"at"`
	CPUPercent      *float64  `json:"cpu_percent"`
	MemoryUsedBytes uint64    `json:"memory_used_bytes"`
	SwapUsedBytes   uint64    `json:"swap_used_bytes"`
}

type NetworkSample struct {
	At                     time.Time `json:"at"`
	Name                   string    `json:"name"`
	DownloadBytesPerSecond *float64  `json:"download_bytes_per_second"`
	UploadBytesPerSecond   *float64  `json:"upload_bytes_per_second"`
}

type Event struct {
	At      time.Time `json:"at"`
	Type    string    `json:"type"`
	Module  string    `json:"module"`
	Outcome string    `json:"outcome"`
	Target  string    `json:"target,omitempty"`
}

func Open(path string) (*Store, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("database path must be absolute")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	dirInfo, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !dirInfo.IsDir() || dirInfo.Mode().Perm() != 0700 {
		return nil, errors.New("state directory must be mode 0700")
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		file, createErr := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if createErr != nil {
			return nil, createErr
		}
		if err := file.Close(); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return nil, errors.New("database file must be regular and mode 0600")
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "_busy_timeout=5000&_foreign_keys=on&_journal_mode=WAL"}
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS metrics (at_ms INTEGER PRIMARY KEY, cpu_percent REAL, memory_used_bytes INTEGER NOT NULL, swap_used_bytes INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS events (id INTEGER PRIMARY KEY, at_ms INTEGER NOT NULL, type TEXT NOT NULL, module TEXT NOT NULL, outcome TEXT NOT NULL, target TEXT NOT NULL DEFAULT '')`,
		`CREATE INDEX IF NOT EXISTS events_at ON events(at_ms)`,
		`CREATE INDEX IF NOT EXISTS events_module_at ON events(module,at_ms)`,
		`CREATE TABLE IF NOT EXISTS network_samples (at_ms INTEGER NOT NULL, name TEXT NOT NULL, download_bytes_per_second REAL, upload_bytes_per_second REAL, PRIMARY KEY(at_ms,name))`,
		`CREATE INDEX IF NOT EXISTS network_samples_name_at ON network_samples(name,at_ms)`,
		`CREATE TABLE IF NOT EXISTS port_baseline (id INTEGER PRIMARY KEY CHECK(id=1), saved_at_ms INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS port_baseline_bindings (protocol TEXT NOT NULL, family TEXT NOT NULL, address TEXT NOT NULL, port INTEGER NOT NULL, binding TEXT NOT NULL, PRIMARY KEY(protocol,family,address,port))`,
		`CREATE TABLE IF NOT EXISTS alert_rules (id INTEGER PRIMARY KEY CHECK(id=1), disk_high INTEGER NOT NULL, service_failed INTEGER NOT NULL, container_unhealthy INTEGER NOT NULL, desktop INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS alert_state (rule TEXT NOT NULL, target TEXT NOT NULL, acknowledged INTEGER NOT NULL DEFAULT 0, fired_at_ms INTEGER NOT NULL, PRIMARY KEY(rule,target))`,
		`CREATE TABLE IF NOT EXISTS alert_notice (rule TEXT NOT NULL, target TEXT NOT NULL, sent_at_ms INTEGER NOT NULL, PRIMARY KEY(rule,target))`,
		`PRAGMA user_version=5`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("migration: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func ValidNetworkName(name string) bool {
	return name != "" && len(name) <= 128 && !strings.ContainsAny(name, "\r\n\x00")
}

func validRate(value *float64) bool {
	return value == nil || (*value >= 0 && !math.IsNaN(*value) && !math.IsInf(*value, 0))
}

func (s *Store) AppendNetwork(ctx context.Context, samples []NetworkSample) error {
	if len(samples) > 128 {
		return errors.New("too many network samples")
	}
	for _, sample := range samples {
		if sample.At.IsZero() || !ValidNetworkName(sample.Name) || !validRate(sample.DownloadBytesPerSecond) || !validRate(sample.UploadBytesPerSecond) {
			return errors.New("invalid network sample")
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, sample := range samples {
		if _, err := tx.ExecContext(ctx, `INSERT INTO network_samples(at_ms,name,download_bytes_per_second,upload_bytes_per_second) VALUES(?,?,?,?) ON CONFLICT(at_ms,name) DO UPDATE SET download_bytes_per_second=excluded.download_bytes_per_second,upload_bytes_per_second=excluded.upload_bytes_per_second`, sample.At.UnixMilli(), sample.Name, sample.DownloadBytesPerSecond, sample.UploadBytesPerSecond); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) NetworkHistory(ctx context.Context, name string, since time.Time, limit int) ([]NetworkSample, error) {
	if !ValidNetworkName(name) || limit < 1 || limit > 10000 {
		return nil, errors.New("invalid network history query")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT at_ms,download_bytes_per_second,upload_bytes_per_second FROM network_samples WHERE name=? AND at_ms>=? ORDER BY at_ms DESC LIMIT ?`, name, since.UnixMilli(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]NetworkSample, 0)
	for rows.Next() {
		var at int64
		var down, up sql.NullFloat64
		if err := rows.Scan(&at, &down, &up); err != nil {
			return nil, err
		}
		item := NetworkSample{At: time.UnixMilli(at).UTC(), Name: name}
		if down.Valid {
			item.DownloadBytesPerSecond = &down.Float64
		}
		if up.Valid {
			item.UploadBytesPerSecond = &up.Float64
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
	return items, nil
}

func (s *Store) AppendMetric(ctx context.Context, sample MetricSample) error {
	if sample.At.IsZero() {
		return errors.New("metric timestamp required")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO metrics(at_ms,cpu_percent,memory_used_bytes,swap_used_bytes) VALUES(?,?,?,?) ON CONFLICT(at_ms) DO UPDATE SET cpu_percent=excluded.cpu_percent,memory_used_bytes=excluded.memory_used_bytes,swap_used_bytes=excluded.swap_used_bytes`, sample.At.UnixMilli(), sample.CPUPercent, sample.MemoryUsedBytes, sample.SwapUsedBytes)
	return err
}

func (s *Store) History(ctx context.Context, since time.Time, limit int) ([]MetricSample, error) {
	if limit < 1 || limit > 10000 {
		return nil, errors.New("limit must be 1..10000")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT at_ms,cpu_percent,memory_used_bytes,swap_used_bytes FROM metrics WHERE at_ms>=? ORDER BY at_ms DESC LIMIT ?`, since.UnixMilli(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]MetricSample, 0)
	for rows.Next() {
		var at int64
		var cpu sql.NullFloat64
		var item MetricSample
		if err := rows.Scan(&at, &cpu, &item.MemoryUsedBytes, &item.SwapUsedBytes); err != nil {
			return nil, err
		}
		item.At = time.UnixMilli(at).UTC()
		if cpu.Valid {
			item.CPUPercent = &cpu.Float64
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
	return items, nil
}

func (s *Store) RecordEvent(ctx context.Context, event Event) error {
	if event.At.IsZero() {
		return errors.New("event timestamp required")
	}
	if !map[string]bool{"startup": true, "shutdown": true, "module_error": true, "module_recovered": true, "read_error": true, "action_request": true, "action_outcome": true, "authorization_failure": true, "config_change": true, "port_new": true, "alert_transition": true, "service_change": true, "container_change": true}[event.Type] {
		return errors.New("invalid event type")
	}
	if event.Module == "" || len(event.Module) > 64 || event.Outcome == "" || len(event.Outcome) > 64 || len(event.Target) > 256 || strings.ContainsAny(event.Module+event.Outcome+event.Target, "\r\n\x00") {
		return errors.New("invalid event fields")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO events(at_ms,type,module,outcome,target) VALUES(?,?,?,?,?)`, event.At.UnixMilli(), event.Type, event.Module, event.Outcome, event.Target)
	return err
}

func (s *Store) Events(ctx context.Context, module string, limit int) ([]Event, error) {
	if limit < 1 || limit > 1000 {
		return nil, errors.New("limit must be 1..1000")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT at_ms,type,module,outcome,target FROM events WHERE (?='' OR module=?) ORDER BY at_ms DESC,id DESC LIMIT ?`, module, module, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Event, 0)
	for rows.Next() {
		var at int64
		var item Event
		if err := rows.Scan(&at, &item.Type, &item.Module, &item.Outcome, &item.Target); err != nil {
			return nil, err
		}
		item.At = time.UnixMilli(at).UTC()
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Prune(ctx context.Context, before time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"metrics", "events", "network_samples"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE at_ms<?", before.UnixMilli()); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM alert_notice WHERE sent_at_ms<?`, before.UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
