package management

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strings"
)

type ServiceIdentity struct {
	Name         string
	Description  string
	FragmentPath string
	ActiveState  string
}

type ServiceRequest struct {
	Scope                string `json:"scope"`
	Operation            string `json:"operation"`
	Name                 string `json:"name"`
	ExpectedDescription  string `json:"expected_description"`
	ExpectedFragmentPath string `json:"expected_fragment_path"`
	Confirmation         string `json:"confirmation"`
}

type ServicePolicy struct {
	CurrentUID int
	Allowed    map[string]bool
	Inspect    func(context.Context, string, string) (ServiceIdentity, error)
	Action     func(context.Context, string, string, string) error
}

var serviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.@:-]{1,128}\.service$`)

func ValidServiceName(name string) bool { return serviceNamePattern.MatchString(name) }

func protectedService(name string) bool {
	lower := strings.ToLower(name)
	for _, prefix := range []string{"systemd-", "dbus", "polkit", "ssh.", "sshd.", "networkmanager", "networking.", "docker.", "containerd.", "localops.", "display-manager.", "gdm.", "lightdm.", "sddm.", "getty@", "user@", "login."} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func ValidServiceRequest(r ServiceRequest) bool {
	return (r.Scope == "user" || r.Scope == "system") &&
		(r.Operation == "start" || r.Operation == "stop" || r.Operation == "restart") &&
		ValidServiceName(r.Name) && !protectedService(r.Name) &&
		len(r.ExpectedDescription) <= 512 &&
		filepath.IsAbs(r.ExpectedFragmentPath) && len(r.ExpectedFragmentPath) <= 4096 &&
		r.Confirmation == strings.ToUpper(r.Operation)+" "+r.Scope+":"+r.Name
}

func (p ServicePolicy) Execute(ctx context.Context, r ServiceRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.CurrentUID <= 0 || !ValidServiceRequest(r) || !p.Allowed[r.Scope+":"+r.Name] || p.Inspect == nil || p.Action == nil {
		return errors.New("service action denied")
	}
	identity, err := p.Inspect(ctx, r.Scope, r.Name)
	if err != nil {
		return err
	}
	if identity.Name != r.Name || (r.ExpectedDescription != "" && identity.Description != r.ExpectedDescription) || identity.FragmentPath != r.ExpectedFragmentPath {
		return errors.New("service target identity changed")
	}
	if (r.Operation == "start" && identity.ActiveState != "inactive") || (r.Operation != "start" && identity.ActiveState != "active") {
		return errors.New("service target state changed")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return p.Action(ctx, r.Scope, r.Operation, r.Name)
}
