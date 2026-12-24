package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/coreos/go-systemd/v22/dbus"
	godbus "github.com/godbus/dbus/v5"
)

type fakeBus struct {
	units       []dbus.UnitStatus
	files       []dbus.UnitFile
	err         error
	activeSince map[string]uint64
}

func (f fakeBus) ListUnitsContext(context.Context) ([]dbus.UnitStatus, error) { return f.units, f.err }
func (f fakeBus) ListUnitFilesContext(context.Context) ([]dbus.UnitFile, error) {
	return f.files, f.err
}
func (f fakeBus) Close() {}
func (f fakeBus) GetUnitPropertyContext(_ context.Context, name, property string) (*dbus.Property, error) {
	if property != "ActiveEnterTimestamp" {
		return nil, errors.New("unexpected property")
	}
	value, ok := f.activeSince[name]
	if !ok {
		return nil, errors.New("unavailable")
	}
	return &dbus.Property{Name: property, Value: godbus.MakeVariant(value)}, nil
}

func TestCollectMergesLoadedAndInstalledServices(t *testing.T) {
	collector := Collector{OpenSystem: func(context.Context) (Bus, error) {
		return fakeBus{units: []dbus.UnitStatus{
			{Name: "alpha.service", Description: "Alpha", ActiveState: "active", SubState: "running"},
			{Name: "failed.service", Description: "Failed", ActiveState: "failed", SubState: "failed"},
			{Name: "socket.socket", ActiveState: "active"},
		}, files: []dbus.UnitFile{
			{Path: "/etc/systemd/system/alpha.service", Type: "enabled"},
			{Path: "/lib/systemd/system/inactive.service", Type: "disabled"},
		}}, nil
	}, OpenUser: func(context.Context) (Bus, error) { return nil, errors.New("no user bus") }}
	got := collector.List(context.Background())
	if got.System.Status != "available" || got.User.Status != "unavailable" {
		t.Fatalf("status = %+v", got)
	}
	if len(got.System.Services) != 3 || got.System.Running != 1 || got.System.Failed != 1 {
		t.Fatalf("system = %+v", got.System)
	}
	if got.System.Services[0].Name != "alpha.service" || got.System.Services[0].UnitFileState != "enabled" || got.System.Services[0].FragmentPath != "/etc/systemd/system/alpha.service" {
		t.Fatalf("alpha = %+v", got.System.Services[0])
	}
	if got.System.Services[2].ActiveState != "inactive" || got.System.Services[2].UnitFileState != "disabled" {
		t.Fatalf("inactive = %+v", got.System.Services[2])
	}
}

func TestCollectClassifiesPermissionAndPartialFailure(t *testing.T) {
	collector := Collector{OpenSystem: func(context.Context) (Bus, error) { return nil, errors.New("permission denied") }, OpenUser: func(context.Context) (Bus, error) {
		return fakeBus{err: errors.New("unit listing failed")}, nil
	}}
	got := collector.List(context.Background())
	if got.System.Status != "permission_denied" || got.User.Status != "unavailable" {
		t.Fatalf("result = %+v", got)
	}
}

func TestCollectReportsActiveUptimeAndUnavailableProperty(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	collector := Collector{Now: func() time.Time { return now }, OpenSystem: func(context.Context) (Bus, error) {
		return fakeBus{units: []dbus.UnitStatus{{Name: "one.service", ActiveState: "active"}, {Name: "two.service", ActiveState: "active"}, {Name: "three.service", ActiveState: "inactive"}}, activeSince: map[string]uint64{"one.service": uint64(now.Add(-90 * time.Second).UnixMicro())}}, nil
	}}
	got := collector.List(context.Background())
	if got.System.Services[0].UptimeSeconds == nil || *got.System.Services[0].UptimeSeconds != 90 {
		t.Fatalf("uptime=%+v", got.System.Services[0])
	}
	if got.System.Services[1].UptimeSeconds != nil || got.System.Services[2].UptimeSeconds != nil {
		t.Fatalf("unavailable not null: %+v", got.System.Services)
	}
}
