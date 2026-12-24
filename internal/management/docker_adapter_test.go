package management

import (
	"context"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type fakeDockerActionClient struct{ start, stop, restart int }

func (f *fakeDockerActionClient) ContainerInspect(context.Context, string, client.ContainerInspectOptions) (client.ContainerInspectResult, error) {
	return client.ContainerInspectResult{Container: container.InspectResponse{ID: fixtureDockerID, Name: "/web", Created: "2026-12-24T00:00:00Z", Config: &container.Config{Image: "web:latest"}, State: &container.State{Status: "running"}}}, nil
}
func (f *fakeDockerActionClient) ContainerStart(context.Context, string, client.ContainerStartOptions) (client.ContainerStartResult, error) {
	f.start++
	return client.ContainerStartResult{}, nil
}
func (f *fakeDockerActionClient) ContainerStop(context.Context, string, client.ContainerStopOptions) (client.ContainerStopResult, error) {
	f.stop++
	return client.ContainerStopResult{}, nil
}
func (f *fakeDockerActionClient) ContainerRestart(context.Context, string, client.ContainerRestartOptions) (client.ContainerRestartResult, error) {
	f.restart++
	return client.ContainerRestartResult{}, nil
}
func (f *fakeDockerActionClient) Close() error { return nil }

func TestDockerActionAdapterUsesOnlySpecifiedLifecycleMethods(t *testing.T) {
	fake := &fakeDockerActionClient{}
	adapter := DockerActionAdapter{Open: func() (DockerActionClient, error) { return fake, nil }}
	identity, err := adapter.Inspect(context.Background(), fixtureDockerID)
	if err != nil {
		t.Fatal(err)
	}
	if identity.ID != fixtureDockerID || identity.Name != "web" || identity.Image != "web:latest" || identity.State != "running" {
		t.Fatalf("identity = %+v", identity)
	}
	for _, op := range []string{"start", "stop", "restart"} {
		if err := adapter.Action(context.Background(), op, fixtureDockerID); err != nil {
			t.Fatal(err)
		}
	}
	if fake.start != 1 || fake.stop != 1 || fake.restart != 1 {
		t.Fatalf("actions = %+v", fake)
	}
	if err := adapter.Action(context.Background(), "delete", fixtureDockerID); err == nil {
		t.Fatal("delete accepted")
	}
}
