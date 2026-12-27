package management

import (
	"context"
	"errors"

	"github.com/coreos/go-systemd/v22/dbus"
)

type ServiceActionBus interface {
	GetUnitPropertiesContext(context.Context, string) (map[string]any, error)
	StartUnitContext(context.Context, string, string, chan<- string) (int, error)
	StopUnitContext(context.Context, string, string, chan<- string) (int, error)
	RestartUnitContext(context.Context, string, string, chan<- string) (int, error)
	Close()
}

type ServiceActionAdapter struct {
	OpenSystem func(context.Context) (ServiceActionBus, error)
	OpenUser   func(context.Context) (ServiceActionBus, error)
}

func NewServiceActionAdapter() ServiceActionAdapter {
	return ServiceActionAdapter{
		OpenSystem: func(ctx context.Context) (ServiceActionBus, error) { return dbus.NewSystemConnectionContext(ctx) },
		OpenUser:   func(ctx context.Context) (ServiceActionBus, error) { return dbus.NewUserConnectionContext(ctx) },
	}
}

func (a ServiceActionAdapter) open(ctx context.Context, scope string) (ServiceActionBus, error) {
	switch scope {
	case "system":
		if a.OpenSystem != nil {
			return a.OpenSystem(ctx)
		}
	case "user":
		if a.OpenUser != nil {
			return a.OpenUser(ctx)
		}
	}
	return nil, errors.New("service bus unavailable")
}

func (a ServiceActionAdapter) Inspect(ctx context.Context, scope, name string) (ServiceIdentity, error) {
	if !ValidServiceName(name) || protectedService(name) {
		return ServiceIdentity{}, errors.New("invalid service target")
	}
	bus, err := a.open(ctx, scope)
	if err != nil {
		return ServiceIdentity{}, err
	}
	defer bus.Close()
	props, err := bus.GetUnitPropertiesContext(ctx, name)
	if err != nil {
		return ServiceIdentity{}, err
	}
	identity := ServiceIdentity{}
	identity.Name, _ = props["Id"].(string)
	identity.Description, _ = props["Description"].(string)
	identity.FragmentPath, _ = props["FragmentPath"].(string)
	identity.ActiveState, _ = props["ActiveState"].(string)
	if identity.Name == "" || identity.FragmentPath == "" || identity.ActiveState == "" {
		return ServiceIdentity{}, errors.New("service identity unavailable")
	}
	return identity, nil
}

func (a ServiceActionAdapter) Action(ctx context.Context, scope, operation, name string) error {
	if !ValidServiceName(name) || protectedService(name) || (operation != "start" && operation != "stop" && operation != "restart") {
		return errors.New("service action denied")
	}
	bus, err := a.open(ctx, scope)
	if err != nil {
		return err
	}
	defer bus.Close()
	result := make(chan string, 1)
	switch operation {
	case "start":
		_, err = bus.StartUnitContext(ctx, name, "replace", result)
	case "stop":
		_, err = bus.StopUnitContext(ctx, name, "replace", result)
	case "restart":
		_, err = bus.RestartUnitContext(ctx, name, "replace", result)
	}
	if err != nil {
		return err
	}
	select {
	case status := <-result:
		if status != "done" {
			return errors.New("service job failed")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
