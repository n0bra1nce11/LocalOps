package docker

import (
	"context"
	"encoding/binary"
	"errors"
	"io"

	"github.com/moby/moby/client"
)

type LogsClient interface {
	ContainerInspect(context.Context, string, client.ContainerInspectOptions) (client.ContainerInspectResult, error)
	ContainerLogs(context.Context, string, client.ContainerLogsOptions) (client.ContainerLogsResult, error)
	Close() error
}

type LogsReader struct{ Open func() (LogsClient, error) }
type Logs struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

func NewLogsReader() LogsReader {
	return LogsReader{Open: func() (LogsClient, error) {
		return client.NewClientWithOpts(client.WithHost("unix:///var/run/docker.sock"), client.WithAPIVersionNegotiation())
	}}
}

func (r LogsReader) Read(ctx context.Context, id string) (Logs, error) {
	if !fullIDPattern.MatchString(id) || r.Open == nil {
		return Logs{}, errors.New("invalid Docker logs target")
	}
	api, err := r.Open()
	if err != nil {
		return Logs{}, err
	}
	defer api.Close()
	inspect, err := api.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return Logs{}, err
	}
	if inspect.Container.ID != id || inspect.Container.Config == nil {
		return Logs{}, errors.New("Docker log target identity unavailable")
	}
	stream, err := api.ContainerLogs(ctx, id, client.ContainerLogsOptions{ShowStdout: true, ShowStderr: true, Tail: "200", Follow: false, Timestamps: true, Details: false})
	if err != nil {
		return Logs{}, err
	}
	defer stream.Close()
	const rawLimit = 128 << 10
	const textLimit = 64 << 10
	raw, err := io.ReadAll(io.LimitReader(stream, rawLimit+1))
	if err != nil {
		return Logs{}, err
	}
	truncated := len(raw) > rawLimit
	if truncated {
		raw = raw[:rawLimit]
	}
	if inspect.Container.Config.Tty {
		if len(raw) > textLimit {
			raw = raw[:textLimit]
			truncated = true
		}
		return Logs{ID: id, Text: string(raw), Truncated: truncated}, nil
	}
	text := make([]byte, 0, min(len(raw), textLimit))
	for len(raw) > 0 {
		if len(raw) < 8 {
			if truncated {
				break
			}
			return Logs{}, errors.New("incomplete Docker log frame")
		}
		if raw[0] != 1 && raw[0] != 2 {
			return Logs{}, errors.New("invalid Docker log stream")
		}
		size := int(binary.BigEndian.Uint32(raw[4:8]))
		if size > textLimit {
			return Logs{}, errors.New("Docker log frame too large")
		}
		if len(raw) < 8+size {
			if truncated {
				break
			}
			return Logs{}, errors.New("incomplete Docker log frame")
		}
		remaining := textLimit - len(text)
		if size > remaining {
			text = append(text, raw[8:8+remaining]...)
			truncated = true
			break
		}
		text = append(text, raw[8:8+size]...)
		raw = raw[8+size:]
	}
	return Logs{ID: id, Text: string(text), Truncated: truncated}, nil
}
