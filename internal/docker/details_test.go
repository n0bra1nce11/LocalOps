package docker

import (
	"context"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type fakeDetailsClient struct {
	result client.ContainerInspectResult
	closed bool
	calls  int
}

func (f *fakeDetailsClient) ContainerInspect(_ context.Context, _ string, _ client.ContainerInspectOptions) (client.ContainerInspectResult, error) {
	f.calls++
	return f.result, nil
}
func (f *fakeDetailsClient) Close() error { f.closed = true; return nil }

func TestDetailsExposeOnlyContainerLifecycleTimes(t *testing.T) {
	fake := &fakeDetailsClient{result: client.ContainerInspectResult{Container: container.InspectResponse{
		ID: statsID, Created: "2026-12-24T10:00:00Z", Name: "/secret", Path: "/secret/command",
		State: &container.State{Status: "running", StartedAt: "2026-12-24T10:01:00Z"},
	}}}
	reader := DetailsReader{Open: func() (DetailsClient, error) { return fake, nil }}
	got, err := reader.Read(context.Background(), statsID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != statsID || got.CreatedAt == nil || got.StartedAt == nil || !got.CreatedAt.Equal(time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)) || !got.StartedAt.Equal(time.Date(2026, 12, 24, 10, 1, 0, 0, time.UTC)) || !fake.closed || fake.calls != 1 {
		t.Fatalf("details=%+v client=%+v", got, fake)
	}
	if got.State != "running" {
		t.Fatalf("state = %q", got.State)
	}
}

func TestDetailsRejectIdentityChangeAndPreserveUnavailableTime(t *testing.T) {
	fake := &fakeDetailsClient{result: client.ContainerInspectResult{Container: container.InspectResponse{ID: "changed", State: &container.State{Status: "exited"}}}}
	reader := DetailsReader{Open: func() (DetailsClient, error) { return fake, nil }}
	if _, err := reader.Read(context.Background(), statsID); err == nil {
		t.Fatal("changed container identity accepted")
	}
	if _, err := reader.Read(context.Background(), "short"); err == nil || fake.calls != 1 {
		t.Fatalf("invalid ID inspected: calls=%d err=%v", fake.calls, err)
	}
	fake.result.Container.ID = statsID
	fake.result.Container.Created = "0001-01-01T00:00:00Z"
	fake.result.Container.State.StartedAt = "not a timestamp"
	got, err := reader.Read(context.Background(), statsID)
	if err != nil || got.CreatedAt != nil || got.StartedAt != nil {
		t.Fatalf("unavailable times = %+v, %v", got, err)
	}
}
