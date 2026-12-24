package docker

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type fakeLogsClient struct {
	body    []byte
	tty     bool
	options client.ContainerLogsOptions
	closed  bool
}

func (f *fakeLogsClient) ContainerInspect(context.Context, string, client.ContainerInspectOptions) (client.ContainerInspectResult, error) {
	return client.ContainerInspectResult{Container: container.InspectResponse{ID: statsID, Config: &container.Config{Tty: f.tty}}}, nil
}
func (f *fakeLogsClient) ContainerLogs(_ context.Context, _ string, options client.ContainerLogsOptions) (client.ContainerLogsResult, error) {
	f.options = options
	return io.NopCloser(bytes.NewReader(f.body)), nil
}
func (f *fakeLogsClient) Close() error { f.closed = true; return nil }

func dockerFrame(stream byte, text string) []byte {
	out := make([]byte, 8+len(text))
	out[0] = stream
	binary.BigEndian.PutUint32(out[4:8], uint32(len(text)))
	copy(out[8:], text)
	return out
}

func TestLogsReadsBoundedDemultiplexedTail(t *testing.T) {
	fake := &fakeLogsClient{body: append(dockerFrame(1, "hello\n"), dockerFrame(2, "error\n")...)}
	reader := LogsReader{Open: func() (LogsClient, error) { return fake, nil }}
	got, err := reader.Read(context.Background(), statsID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "hello\nerror\n" || got.Truncated || fake.options.Follow || fake.options.Tail != "200" || !fake.options.ShowStdout || !fake.options.ShowStderr || !fake.closed {
		t.Fatalf("logs=%+v client=%+v", got, fake)
	}
}

func TestLogsHandlesTTYAndRejectsOversizeFrame(t *testing.T) {
	fake := &fakeLogsClient{tty: true, body: []byte("plain\n")}
	reader := LogsReader{Open: func() (LogsClient, error) { return fake, nil }}
	got, err := reader.Read(context.Background(), statsID)
	if err != nil || got.Text != "plain\n" {
		t.Fatalf("logs=%+v err=%v", got, err)
	}
	if _, err := reader.Read(context.Background(), "short"); err == nil {
		t.Fatal("short ID accepted")
	}
	fake.tty = false
	fake.body = make([]byte, 8)
	fake.body[0] = 1
	binary.BigEndian.PutUint32(fake.body[4:8], 1<<20)
	if _, err := reader.Read(context.Background(), statsID); err == nil {
		t.Fatal("oversized frame accepted")
	}
	fake.tty = true
	fake.body = []byte(strings.Repeat("x", 131073))
	got, err = reader.Read(context.Background(), statsID)
	if err != nil || !got.Truncated || len(got.Text) > 65536 {
		t.Fatalf("logs=%+v err=%v", got, err)
	}
}
