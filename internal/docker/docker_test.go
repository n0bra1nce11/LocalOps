package docker

import (
	"context"
	"errors"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/api/types/volume"
	"github.com/moby/moby/client"
)

type fakeClient struct {
	containers []container.Summary
	networks   []network.Summary
	volumes    []volume.Volume
	err        error
}

func (f fakeClient) ContainerList(context.Context, client.ContainerListOptions) (client.ContainerListResult, error) {
	return client.ContainerListResult{Items: f.containers}, f.err
}
func (f fakeClient) NetworkList(context.Context, client.NetworkListOptions) (client.NetworkListResult, error) {
	return client.NetworkListResult{Items: f.networks}, f.err
}
func (f fakeClient) VolumeList(context.Context, client.VolumeListOptions) (client.VolumeListResult, error) {
	return client.VolumeListResult{Items: f.volumes}, f.err
}
func (f fakeClient) Close() error { return nil }

func TestCollectNormalizesOnlyExpectedDockerFields(t *testing.T) {
	c := Collector{Open: func() (Reader, error) {
		return fakeClient{containers: []container.Summary{
			{ID: "1234567890abcdef", Names: []string{"/web"}, Image: "web:latest", Created: 1234, State: "running", Labels: map[string]string{"com.docker.compose.project": "dev", "secret": "do not reveal"}, Ports: []container.PortSummary{{PrivatePort: 80, PublicPort: 8080, Type: "tcp"}}},
			{ID: "abcdef0123456789", Names: []string{"/db"}, Image: "postgres", State: "exited"},
		}, networks: []network.Summary{{Network: network.Network{ID: "networkid", Name: "bridge", Driver: "bridge"}}}, volumes: []volume.Volume{{Name: "data", Driver: "local", Mountpoint: "/secret/path"}}}, nil
	}}
	got := c.List(context.Background())
	if got.Status != "available" || got.Running != 1 || len(got.Containers) != 2 || len(got.Networks) != 1 || len(got.Volumes) != 1 {
		t.Fatalf("snapshot = %+v", got)
	}
	if got.Containers[1].Name != "web" || got.Containers[1].ComposeProject != "dev" || got.Containers[1].Ports[0].HostPort != 8080 {
		t.Fatalf("container = %+v", got.Containers[1])
	}
	if got.Volumes[0].Name != "data" || got.Volumes[0].Driver != "local" {
		t.Fatalf("volume = %+v", got.Volumes[0])
	}
}

func TestCollectUnavailableAndPermissionDenied(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{{errors.New("socket unavailable"), "unavailable"}, {errors.New("permission denied"), "permission_denied"}} {
		c := Collector{Open: func() (Reader, error) { return nil, tc.err }}
		if got := c.List(context.Background()); got.Status != tc.want || len(got.Containers) != 0 {
			t.Fatalf("status = %+v", got)
		}
	}
}
