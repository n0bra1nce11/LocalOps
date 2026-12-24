package management

import (
	"context"
	"errors"
	"strings"

	"github.com/moby/moby/client"
)

type DockerActionClient interface {
	ContainerInspect(context.Context, string, client.ContainerInspectOptions) (client.ContainerInspectResult, error)
	ContainerStart(context.Context, string, client.ContainerStartOptions) (client.ContainerStartResult, error)
	ContainerStop(context.Context, string, client.ContainerStopOptions) (client.ContainerStopResult, error)
	ContainerRestart(context.Context, string, client.ContainerRestartOptions) (client.ContainerRestartResult, error)
	Close() error
}

type DockerActionAdapter struct {
	Open func() (DockerActionClient, error)
}

func NewDockerActionAdapter() DockerActionAdapter {
	return DockerActionAdapter{Open: func() (DockerActionClient, error) {
		return client.NewClientWithOpts(client.WithHost("unix:///var/run/docker.sock"), client.WithAPIVersionNegotiation())
	}}
}

func (a DockerActionAdapter) Inspect(ctx context.Context, id string) (DockerIdentity, error) {
	if !ValidDockerID(id) || a.Open == nil {
		return DockerIdentity{}, errors.New("invalid Docker target")
	}
	api, err := a.Open()
	if err != nil {
		return DockerIdentity{}, err
	}
	defer api.Close()
	result, err := api.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return DockerIdentity{}, err
	}
	item := result.Container
	if item.Config == nil || item.State == nil {
		return DockerIdentity{}, errors.New("Docker target identity unavailable")
	}
	return DockerIdentity{ID: item.ID, Name: strings.TrimPrefix(item.Name, "/"), Image: item.Config.Image, Created: item.Created, State: string(item.State.Status)}, nil
}

func (a DockerActionAdapter) Action(ctx context.Context, op, id string) error {
	if !ValidDockerID(id) || a.Open == nil || (op != "start" && op != "stop" && op != "restart") {
		return errors.New("Docker action denied")
	}
	api, err := a.Open()
	if err != nil {
		return err
	}
	defer api.Close()
	switch op {
	case "start":
		_, err = api.ContainerStart(ctx, id, client.ContainerStartOptions{})
	case "stop":
		_, err = api.ContainerStop(ctx, id, client.ContainerStopOptions{})
	case "restart":
		_, err = api.ContainerRestart(ctx, id, client.ContainerRestartOptions{})
	}
	return err
}
