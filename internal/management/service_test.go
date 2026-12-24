package management

import (
	"context"
	"testing"
)

func TestServicePolicyRequiresAllowlistIdentityStateAndConfirmation(t *testing.T) {
	identity := ServiceIdentity{Name: "localops-demo.service", Description: "Demo", FragmentPath: "/home/test/.config/systemd/user/localops-demo.service", ActiveState: "active"}
	called := 0
	policy := ServicePolicy{CurrentUID: 1000, Allowed: map[string]bool{"user:localops-demo.service": true}, Inspect: func(context.Context, string, string) (ServiceIdentity, error) { return identity, nil }, Action: func(context.Context, string, string, string) error { called++; return nil }}
	valid := ServiceRequest{Scope: "user", Operation: "stop", Name: identity.Name, ExpectedDescription: identity.Description, ExpectedFragmentPath: identity.FragmentPath, Confirmation: "STOP user:localops-demo.service"}
	for _, request := range []ServiceRequest{
		{Scope: "user", Operation: "disable", Name: identity.Name, ExpectedDescription: identity.Description, ExpectedFragmentPath: identity.FragmentPath, Confirmation: "DISABLE user:localops-demo.service"},
		{Scope: "user", Operation: "stop", Name: identity.Name, ExpectedDescription: identity.Description, ExpectedFragmentPath: identity.FragmentPath, Confirmation: "yes"},
		{Scope: "user", Operation: "stop", Name: identity.Name, ExpectedDescription: identity.Description, ExpectedFragmentPath: "/tmp/replaced.service", Confirmation: "STOP user:localops-demo.service"},
		{Scope: "system", Operation: "stop", Name: identity.Name, ExpectedDescription: identity.Description, ExpectedFragmentPath: identity.FragmentPath, Confirmation: "STOP system:localops-demo.service"},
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

func TestServicePolicyProtectsCriticalUnitsEvenIfAllowlisted(t *testing.T) {
	for _, name := range []string{"dbus.service", "systemd-logind.service", "ssh.service", "NetworkManager.service", "docker.service", "localops.service"} {
		policy := ServicePolicy{CurrentUID: 1000, Allowed: map[string]bool{"system:" + name: true}, Inspect: func(context.Context, string, string) (ServiceIdentity, error) {
			t.Fatal("protected unit inspected")
			return ServiceIdentity{}, nil
		}, Action: func(context.Context, string, string, string) error { t.Fatal("protected unit changed"); return nil }}
		request := ServiceRequest{Scope: "system", Operation: "stop", Name: name, ExpectedDescription: "critical", ExpectedFragmentPath: "/usr/lib/systemd/system/" + name, Confirmation: "STOP system:" + name}
		if err := policy.Execute(context.Background(), request); err == nil {
			t.Fatalf("accepted protected %s", name)
		}
	}
}

func TestServicePolicyStartRequiresInactiveTargetAndNonRoot(t *testing.T) {
	identity := ServiceIdentity{Name: "demo.service", Description: "Demo", FragmentPath: "/home/test/demo.service", ActiveState: "inactive"}
	request := ServiceRequest{Scope: "user", Operation: "start", Name: identity.Name, ExpectedDescription: identity.Description, ExpectedFragmentPath: identity.FragmentPath, Confirmation: "START user:demo.service"}
	policy := ServicePolicy{CurrentUID: 0, Allowed: map[string]bool{"user:demo.service": true}, Inspect: func(context.Context, string, string) (ServiceIdentity, error) { return identity, nil }, Action: func(context.Context, string, string, string) error { return nil }}
	if err := policy.Execute(context.Background(), request); err == nil {
		t.Fatal("root permitted")
	}
	policy.CurrentUID = 1000
	if err := policy.Execute(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	identity.ActiveState = "active"
	if err := policy.Execute(context.Background(), request); err == nil {
		t.Fatal("active start permitted")
	}
}

func TestServicePolicyCanStartInstalledInactiveUnitWithUnknownDescription(t *testing.T) {
	identity := ServiceIdentity{Name:"demo.service",Description:"Demo",FragmentPath:"/home/test/demo.service",ActiveState:"inactive"}
	request := ServiceRequest{Scope:"user",Operation:"start",Name:identity.Name,ExpectedFragmentPath:identity.FragmentPath,Confirmation:"START user:demo.service"}
	policy := ServicePolicy{CurrentUID:1000,Allowed:map[string]bool{"user:demo.service":true},Inspect:func(context.Context,string,string)(ServiceIdentity,error){return identity,nil},Action:func(context.Context,string,string,string)error{return nil}}
	if err := policy.Execute(context.Background(),request); err != nil { t.Fatal(err) }
}
