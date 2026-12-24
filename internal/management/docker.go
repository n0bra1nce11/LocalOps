package management

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
)

type DockerIdentity struct {
	ID      string
	Name    string
	Image   string
	Created string
	State   string
}
type DockerRequest struct {
	Operation       string `json:"operation"`
	ID              string `json:"id"`
	ExpectedName    string `json:"expected_name"`
	ExpectedImage   string `json:"expected_image"`
	ExpectedCreated string `json:"expected_created"`
	Confirmation    string `json:"confirmation"`
}
type DockerPolicy struct {
	CurrentUID int
	AllowedIDs map[string]bool
	Inspect    func(context.Context, string) (DockerIdentity, error)
	Action     func(context.Context, string, string) error
}

var dockerIDPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func ValidDockerID(id string) bool { return dockerIDPattern.MatchString(id) }

func ValidDockerRequest(r DockerRequest) bool {
	if !ValidDockerID(r.ID) || (r.Operation != "start" && r.Operation != "stop" && r.Operation != "restart") || r.ExpectedName == "" || len(r.ExpectedName) > 128 || r.ExpectedImage == "" || len(r.ExpectedImage) > 256 || r.Confirmation != strings.ToUpper(r.Operation)+" "+r.ID {
		return false
	}
	_, err := time.Parse(time.RFC3339Nano, r.ExpectedCreated)
	return err == nil
}

func (p DockerPolicy) Execute(ctx context.Context, r DockerRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.CurrentUID <= 0 || !ValidDockerRequest(r) || !p.AllowedIDs[r.ID] || p.Inspect == nil || p.Action == nil {
		return errors.New("Docker action denied")
	}
	identity, err := p.Inspect(ctx, r.ID)
	if err != nil {
		return err
	}
	expectedTime, _ := time.Parse(time.RFC3339Nano, r.ExpectedCreated)
	actualTime, err := time.Parse(time.RFC3339Nano, identity.Created)
	if err != nil || identity.ID != r.ID || identity.Name != r.ExpectedName || identity.Image != r.ExpectedImage || actualTime.Unix() != expectedTime.Unix() {
		return errors.New("Docker target identity changed")
	}
	if (r.Operation == "start" && identity.State != "created" && identity.State != "exited") || (r.Operation != "start" && identity.State != "running") {
		return errors.New("Docker target state changed")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return p.Action(ctx, r.Operation, r.ID)
}
