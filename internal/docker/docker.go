package docker

import (
	"context"
	"errors"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/moby/moby/client"
)

// Reader contains only the Docker SDK reads exposed by the inventory adapter.
type Reader interface {
	ContainerList(context.Context, client.ContainerListOptions) (client.ContainerListResult, error)
	NetworkList(context.Context, client.NetworkListOptions) (client.NetworkListResult, error)
	VolumeList(context.Context, client.VolumeListOptions) (client.VolumeListResult, error)
	Close() error
}

type Port struct {
	ContainerPort uint16 `json:"container_port"`
	HostPort      uint16 `json:"host_port"`
	HostIP        string `json:"host_ip"`
	Protocol      string `json:"protocol"`
}

type Container struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Image          string    `json:"image"`
	CreatedAt      time.Time `json:"created_at"`
	State          string    `json:"state"`
	Health         *string   `json:"health"`
	ComposeProject string    `json:"compose_project"`
	Ports          []Port    `json:"ports"`
}

type Network struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Driver string `json:"driver"`
}

type Volume struct {
	Name   string `json:"name"`
	Driver string `json:"driver"`
}

type Snapshot struct {
	Timestamp      time.Time   `json:"timestamp"`
	Status         string      `json:"status"`
	Containers     []Container `json:"containers"`
	Running        int         `json:"running"`
	NetworksStatus string      `json:"networks_status"`
	Networks       []Network   `json:"networks"`
	VolumesStatus  string      `json:"volumes_status"`
	Volumes        []Volume    `json:"volumes"`
}

type Collector struct{ Open func() (Reader, error) }

func New() Collector {
	// Intentionally ignore DOCKER_HOST and TLS environment settings. Version 1
	// reads only the local Unix socket and inherits the caller's OS permissions.
	return Collector{Open: func() (Reader, error) {
		return client.NewClientWithOpts(client.WithHost("unix:///var/run/docker.sock"), client.WithAPIVersionNegotiation())
	}}
}

func (c Collector) List(ctx context.Context) Snapshot {
	out := Snapshot{Timestamp: time.Now().UTC(), Status: "unavailable", Containers: []Container{}, NetworksStatus: "unavailable", Networks: []Network{}, VolumesStatus: "unavailable", Volumes: []Volume{}}
	if c.Open == nil {
		return out
	}
	api, err := c.Open()
	if err != nil {
		out.Status = classify(err)
		return out
	}
	defer api.Close()
	listed, err := api.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		out.Status = classify(err)
		return out
	}
	for _, item := range listed.Items {
		name := ""
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}
		entry := Container{ID: item.ID, Name: name, Image: item.Image, State: string(item.State), ComposeProject: item.Labels["com.docker.compose.project"], Ports: []Port{}}
		if item.Created > 0 {
			entry.CreatedAt = time.Unix(item.Created, 0).UTC()
		}
		if item.Health != nil {
			health := string(item.Health.Status)
			entry.Health = &health
		}
		for _, p := range item.Ports {
			hostIP := ""
			if p.IP.IsValid() {
				hostIP = p.IP.String()
			}
			entry.Ports = append(entry.Ports, Port{ContainerPort: p.PrivatePort, HostPort: p.PublicPort, HostIP: hostIP, Protocol: p.Type})
		}
		if entry.State == "running" {
			out.Running++
		}
		out.Containers = append(out.Containers, entry)
	}
	sort.Slice(out.Containers, func(i, j int) bool { return out.Containers[i].Name < out.Containers[j].Name })
	out.Status = "available"
	if networks, err := api.NetworkList(ctx, client.NetworkListOptions{}); err == nil {
		out.NetworksStatus = "available"
		for _, n := range networks.Items {
			out.Networks = append(out.Networks, Network{ID: n.ID, Name: n.Name, Driver: n.Driver})
		}
		sort.Slice(out.Networks, func(i, j int) bool { return out.Networks[i].Name < out.Networks[j].Name })
	} else {
		out.NetworksStatus = classify(err)
	}
	if volumes, err := api.VolumeList(ctx, client.VolumeListOptions{}); err == nil {
		out.VolumesStatus = "available"
		for _, v := range volumes.Items {
			out.Volumes = append(out.Volumes, Volume{Name: v.Name, Driver: v.Driver})
		}
		sort.Slice(out.Volumes, func(i, j int) bool { return out.Volumes[i].Name < out.Volumes[j].Name })
	} else {
		out.VolumesStatus = classify(err)
	}
	return out
}

func classify(err error) string {
	if errors.Is(err, os.ErrPermission) || strings.Contains(strings.ToLower(err.Error()), "permission denied") || strings.Contains(strings.ToLower(err.Error()), "access denied") {
		return "permission_denied"
	}
	return "unavailable"
}
