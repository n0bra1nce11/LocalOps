package services

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/coreos/go-systemd/v22/dbus"
)

// Bus is the narrow, read-only part of the systemd D-Bus client used here.
type Bus interface {
	ListUnitsContext(context.Context) ([]dbus.UnitStatus, error)
	ListUnitFilesContext(context.Context) ([]dbus.UnitFile, error)
	GetUnitPropertyContext(context.Context, string, string) (*dbus.Property, error)
	Close()
}

type Service struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	ActiveState   string `json:"active_state"`
	SubState      string `json:"sub_state"`
	UnitFileState string `json:"unit_file_state"`
	FragmentPath  string `json:"fragment_path"`
	UptimeSeconds *int64 `json:"uptime_seconds"`
}

type Scope struct {
	Status   string    `json:"status"`
	Services []Service `json:"services"`
	Running  int       `json:"running"`
	Failed   int       `json:"failed"`
}

type Snapshot struct {
	Timestamp time.Time `json:"timestamp"`
	System    Scope     `json:"system"`
	User      Scope     `json:"user"`
}

type Collector struct {
	OpenSystem func(context.Context) (Bus, error)
	OpenUser   func(context.Context) (Bus, error)
	Now        func() time.Time
}

func New() Collector {
	return Collector{
		OpenSystem: func(ctx context.Context) (Bus, error) { return dbus.NewSystemConnectionContext(ctx) },
		OpenUser:   func(ctx context.Context) (Bus, error) { return dbus.NewUserConnectionContext(ctx) },
		Now:        time.Now,
	}
}

func (c Collector) List(ctx context.Context) Snapshot {
	now := time.Now()
	if c.Now != nil {
		now = c.Now()
	}
	return Snapshot{Timestamp: now.UTC(), System: collectScope(ctx, c.OpenSystem, now), User: collectScope(ctx, c.OpenUser, now)}
}

func collectScope(ctx context.Context, open func(context.Context) (Bus, error), now time.Time) Scope {
	scope := Scope{Status: "unavailable", Services: []Service{}}
	if open == nil {
		return scope
	}
	bus, err := open(ctx)
	if err != nil {
		scope.Status = classify(err)
		return scope
	}
	defer bus.Close()
	units, err := bus.ListUnitsContext(ctx)
	if err != nil {
		scope.Status = classify(err)
		return scope
	}
	files, err := bus.ListUnitFilesContext(ctx)
	if err != nil {
		scope.Status = classify(err)
		return scope
	}
	byName := make(map[string]Service, len(units)+len(files))
	for _, unit := range units {
		if !strings.HasSuffix(unit.Name, ".service") {
			continue
		}
		byName[unit.Name] = Service{Name: unit.Name, Description: unit.Description, ActiveState: unit.ActiveState, SubState: unit.SubState, UnitFileState: "unknown"}
	}
	for _, file := range files {
		name := filepath.Base(file.Path)
		if !strings.HasSuffix(name, ".service") {
			continue
		}
		service, ok := byName[name]
		if !ok {
			service = Service{Name: name, ActiveState: "inactive", SubState: "unknown"}
		}
		service.UnitFileState = file.Type
		service.FragmentPath = file.Path
		byName[name] = service
	}
	for _, service := range byName {
		if service.ActiveState == "active" {
			scope.Running++
		}
		if service.ActiveState == "failed" {
			scope.Failed++
		}
		scope.Services = append(scope.Services, service)
	}
	sort.Slice(scope.Services, func(i, j int) bool { return scope.Services[i].Name < scope.Services[j].Name })
	propertyCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reads := 0
	for i := range scope.Services {
		if scope.Services[i].ActiveState != "active" || reads >= 64 || propertyCtx.Err() != nil {
			continue
		}
		reads++
		property, err := bus.GetUnitPropertyContext(propertyCtx, scope.Services[i].Name, "ActiveEnterTimestamp")
		if err != nil || property == nil {
			continue
		}
		microseconds, ok := property.Value.Value().(uint64)
		if !ok || microseconds == 0 || microseconds > math.MaxInt64 {
			continue
		}
		started := time.UnixMicro(int64(microseconds))
		if started.After(now) {
			continue
		}
		seconds := int64(now.Sub(started) / time.Second)
		scope.Services[i].UptimeSeconds = &seconds
	}
	scope.Status = "available"
	return scope
}

func classify(err error) string {
	if errors.Is(err, os.ErrPermission) || strings.Contains(strings.ToLower(err.Error()), "permission denied") || strings.Contains(strings.ToLower(err.Error()), "access denied") {
		return "permission_denied"
	}
	return "unavailable"
}
