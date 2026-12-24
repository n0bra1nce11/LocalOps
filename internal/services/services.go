package services

import (
	"context"
	"errors"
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
	Close()
}

type Service struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	ActiveState   string `json:"active_state"`
	SubState      string `json:"sub_state"`
	UnitFileState string `json:"unit_file_state"`
	FragmentPath  string `json:"fragment_path"`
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
}

func New() Collector {
	return Collector{
		OpenSystem: func(ctx context.Context) (Bus, error) { return dbus.NewSystemConnectionContext(ctx) },
		OpenUser:   func(ctx context.Context) (Bus, error) { return dbus.NewUserConnectionContext(ctx) },
	}
}

func (c Collector) List(ctx context.Context) Snapshot {
	return Snapshot{Timestamp: time.Now().UTC(), System: collectScope(ctx, c.OpenSystem), User: collectScope(ctx, c.OpenUser)}
}

func collectScope(ctx context.Context, open func(context.Context) (Bus, error)) Scope {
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
	scope.Status = "available"
	return scope
}

func classify(err error) string {
	if errors.Is(err, os.ErrPermission) || strings.Contains(strings.ToLower(err.Error()), "permission denied") || strings.Contains(strings.ToLower(err.Error()), "access denied") {
		return "permission_denied"
	}
	return "unavailable"
}
