package management

import (
	"context"
	"testing"
)

const fixtureDockerID = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestDockerPolicyRequiresAllowlistIdentityStateAndConfirmation(t *testing.T) {
	identity := DockerIdentity{ID: fixtureDockerID, Name: "web", Image: "web:latest", Created: "2026-12-24T00:00:00Z", State: "running"}
	called := 0
	policy := DockerPolicy{CurrentUID: 1000, AllowedIDs: map[string]bool{fixtureDockerID: true}, Inspect: func(context.Context, string) (DockerIdentity, error) { return identity, nil }, Action: func(context.Context, string, string) error { called++; return nil }}
	valid := DockerRequest{Operation: "stop", ID: fixtureDockerID, ExpectedName: "web", ExpectedImage: "web:latest", ExpectedCreated: "2026-12-24T00:00:00Z", Confirmation: "STOP " + fixtureDockerID}
	for _, request := range []DockerRequest{
		{Operation: "delete", ID: fixtureDockerID, ExpectedName: "web", ExpectedImage: "web:latest", ExpectedCreated: identity.Created, Confirmation: "DELETE " + fixtureDockerID},
		{Operation: "start", ID: fixtureDockerID, ExpectedName: "web", ExpectedImage: "web:latest", ExpectedCreated: identity.Created, Confirmation: "START " + fixtureDockerID},
		{Operation: "stop", ID: fixtureDockerID, ExpectedName: "db", ExpectedImage: "web:latest", ExpectedCreated: identity.Created, Confirmation: "STOP " + fixtureDockerID},
		{Operation: "stop", ID: fixtureDockerID, ExpectedName: "web", ExpectedImage: "web:latest", ExpectedCreated: identity.Created, Confirmation: "yes"},
	} {
		if err := policy.Execute(context.Background(), request); err == nil {
			t.Fatalf("accepted %+v", request)
		}
	}
	if called != 0 {
		t.Fatalf("called %d invalid actions", called)
	}
	if err := policy.Execute(context.Background(), valid); err != nil {
		t.Fatal(err)
	}
	if called != 1 {
		t.Fatalf("called %d", called)
	}
}

func TestDockerPolicyDefaultDenyAndStartStoppedContainer(t *testing.T) {
	identity := DockerIdentity{ID: fixtureDockerID, Name: "web", Image: "web:latest", Created: "2026-12-24T00:00:00Z", State: "exited"}
	request := DockerRequest{Operation: "start", ID: fixtureDockerID, ExpectedName: "web", ExpectedImage: "web:latest", ExpectedCreated: identity.Created, Confirmation: "START " + fixtureDockerID}
	policy := DockerPolicy{CurrentUID: 1000, Inspect: func(context.Context, string) (DockerIdentity, error) {
		t.Fatal("unexpected inspect")
		return identity, nil
	}, Action: func(context.Context, string, string) error { t.Fatal("unexpected action"); return nil }}
	if err := policy.Execute(context.Background(), request); err == nil {
		t.Fatal("default deny failed")
	}
	policy.AllowedIDs = map[string]bool{fixtureDockerID: true}
	policy.Inspect = func(context.Context, string) (DockerIdentity, error) { return identity, nil }
	policy.Action = func(_ context.Context, op, id string) error {
		if op != "start" || id != fixtureDockerID {
			t.Fatal("wrong action")
		}
		return nil
	}
	if err := policy.Execute(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	identity.State = "paused"
	if err := policy.Execute(context.Background(), request); err == nil {
		t.Fatal("paused container start accepted")
	}
}
