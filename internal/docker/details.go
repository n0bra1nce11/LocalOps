package docker

import (
	"context"
	"errors"
	"time"

	"github.com/moby/moby/client"
)

// DetailsClient is limited to one metadata read from the local Docker socket.
type DetailsClient interface {
	ContainerInspect(context.Context, string, client.ContainerInspectOptions) (client.ContainerInspectResult, error)
	Close() error
}

type DetailsReader struct{ Open func() (DetailsClient, error) }

type Details struct {
	ID        string     `json:"id"`
	State     string     `json:"state"`
	CreatedAt *time.Time `json:"created_at"`
	StartedAt *time.Time `json:"started_at"`
}

func NewDetailsReader() DetailsReader {
	return DetailsReader{Open: func() (DetailsClient, error) {
		return client.NewClientWithOpts(client.WithHost("unix:///var/run/docker.sock"), client.WithAPIVersionNegotiation())
	}}
}

func (r DetailsReader) Read(ctx context.Context, id string) (Details, error) {
	if !fullIDPattern.MatchString(id) || r.Open == nil {
		return Details{}, errors.New("invalid Docker details target")
	}
	api, err := r.Open()
	if err != nil {
		return Details{}, err
	}
	defer api.Close()
	result, err := api.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return Details{}, err
	}
	item := result.Container
	if item.ID != id || item.State == nil {
		return Details{}, errors.New("Docker details target identity unavailable")
	}
	return Details{ID: id, State: string(item.State.Status), CreatedAt: parseDockerTime(item.Created), StartedAt: parseDockerTime(item.State.StartedAt)}, nil
}

func parseDockerTime(raw string) *time.Time {
	at, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil || at.IsZero() {
		return nil
	}
	at = at.UTC()
	return &at
}
