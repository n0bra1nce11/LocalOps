package management

import (
	"context"
	"errors"
	"testing"
)

type fakeServiceBus struct {
	props  map[string]any
	result string
	called string
	closed bool
}

func (f *fakeServiceBus) GetUnitPropertiesContext(context.Context, string) (map[string]any, error) {
	return f.props, nil
}
func (f *fakeServiceBus) StartUnitContext(_ context.Context, name, mode string, ch chan<- string) (int, error) {
	f.called = "start:" + name + ":" + mode
	ch <- f.result
	return 1, nil
}
func (f *fakeServiceBus) StopUnitContext(_ context.Context, name, mode string, ch chan<- string) (int, error) {
	f.called = "stop:" + name + ":" + mode
	ch <- f.result
	return 1, nil
}
func (f *fakeServiceBus) RestartUnitContext(_ context.Context, name, mode string, ch chan<- string) (int, error) {
	f.called = "restart:" + name + ":" + mode
	ch <- f.result
	return 1, nil
}
func (f *fakeServiceBus) Close() { f.closed = true }

func TestServiceAdapterInspectsAndExecutesNarrowJobs(t *testing.T) {
	bus := &fakeServiceBus{props: map[string]any{"Id": "demo.service", "Description": "Demo", "FragmentPath": "/home/test/demo.service", "ActiveState": "active"}, result: "done"}
	adapter := ServiceActionAdapter{OpenSystem: func(context.Context) (ServiceActionBus, error) { t.Fatal("system bus opened"); return nil, nil }, OpenUser: func(context.Context) (ServiceActionBus, error) { return bus, nil }}
	identity, err := adapter.Inspect(context.Background(), "user", "demo.service")
	if err != nil || identity.Name != "demo.service" || identity.FragmentPath != "/home/test/demo.service" || !bus.closed {
		t.Fatalf("identity=%+v err=%v closed=%v", identity, err, bus.closed)
	}
	bus.closed = false
	if err := adapter.Action(context.Background(), "user", "restart", "demo.service"); err != nil {
		t.Fatal(err)
	}
	if bus.called != "restart:demo.service:replace" || !bus.closed {
		t.Fatalf("called=%q closed=%v", bus.called, bus.closed)
	}
}

func TestServiceAdapterAllowsMissingOptionalDescription(t *testing.T) {
	bus := &fakeServiceBus{props: map[string]any{
		"Id": "demo.service", "Description": "", "FragmentPath": "/home/test/demo.service", "ActiveState": "inactive",
	}}
	adapter := ServiceActionAdapter{OpenUser: func(context.Context) (ServiceActionBus, error) { return bus, nil }}
	identity, err := adapter.Inspect(context.Background(), "user", "demo.service")
	if err != nil || identity.Name != "demo.service" || identity.FragmentPath != "/home/test/demo.service" || identity.Description != "" {
		t.Fatalf("identity=%+v err=%v", identity, err)
	}
}

func TestServiceAdapterRejectsMissingRequiredIdentityFields(t *testing.T) {
	for _, field := range []string{"Id", "FragmentPath", "ActiveState"} {
		t.Run(field, func(t *testing.T) {
			props := map[string]any{"Id": "demo.service", "FragmentPath": "/home/test/demo.service", "ActiveState": "inactive"}
			delete(props, field)
			bus := &fakeServiceBus{props: props}
			adapter := ServiceActionAdapter{OpenUser: func(context.Context) (ServiceActionBus, error) { return bus, nil }}
			if _, err := adapter.Inspect(context.Background(), "user", "demo.service"); err == nil {
				t.Fatal("incomplete service identity accepted")
			}
		})
	}
}

func TestServiceAdapterRejectsInvalidTargetAndFailedJob(t *testing.T) {
	bus := &fakeServiceBus{result: "failed"}
	adapter := ServiceActionAdapter{OpenUser: func(context.Context) (ServiceActionBus, error) { return bus, nil }}
	if err := adapter.Action(context.Background(), "user", "delete", "demo.service"); err == nil {
		t.Fatal("delete accepted")
	}
	if err := adapter.Action(context.Background(), "user", "stop", "../demo.service"); err == nil {
		t.Fatal("path accepted")
	}
	if err := adapter.Action(context.Background(), "user", "stop", "demo.service"); err == nil {
		t.Fatal("failed job reported success")
	}
	adapter.OpenUser = func(context.Context) (ServiceActionBus, error) { return nil, errors.New("denied") }
	if err := adapter.Action(context.Background(), "user", "stop", "demo.service"); err == nil {
		t.Fatal("bus denial ignored")
	}
}
