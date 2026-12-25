package management

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	systemddbus "github.com/coreos/go-systemd/v22/dbus"
	"github.com/godbus/dbus/v5"
)

type disposableSystemdManager struct {
	conn  *dbus.Conn
	calls chan string
}

func (m *disposableSystemdManager) StopUnit(name, mode string) (dbus.ObjectPath, *dbus.Error) {
	job := dbus.ObjectPath("/org/freedesktop/systemd1/job/1")
	m.calls <- name + ":" + mode
	go func() {
		time.Sleep(50 * time.Millisecond)
		_ = m.conn.Emit(dbus.ObjectPath("/org/freedesktop/systemd1"), "org.freedesktop.systemd1.Manager.JobRemoved", uint32(1), job, name, "done")
	}()
	return job, nil
}

type disposableUnitProperties struct{}

func (disposableUnitProperties) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	if iface != "org.freedesktop.systemd1.Unit" {
		return nil, dbus.MakeFailedError(context.Canceled)
	}
	return map[string]dbus.Variant{
		"Id":           dbus.MakeVariant("demo.service"),
		"Description":  dbus.MakeVariant("Disposable demo"),
		"FragmentPath": dbus.MakeVariant("/tmp/localops-disposable-demo.service"),
		"ActiveState":  dbus.MakeVariant("active"),
	}, nil
}

func TestServicePolicyOnDisposablePrivateBus(t *testing.T) {
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("dbus-daemon unavailable")
	}
	busCtx, stopBus := context.WithCancel(context.Background())
	command := exec.CommandContext(busCtx, "dbus-daemon", "--session", "--nofork", "--print-address=1")
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { stopBus(); _ = command.Wait() }()
	addressResult := make(chan string, 1)
	go func() {
		address, _ := bufio.NewReader(stdout).ReadString('\n')
		addressResult <- strings.TrimSpace(address)
	}()
	var address string
	select {
	case address = <-addressResult:
	case <-time.After(3 * time.Second):
		t.Fatal("private D-Bus daemon did not provide an address")
	}
	if !strings.HasPrefix(address, "unix:") {
		t.Fatalf("unexpected private bus address %q", address)
	}
	// The daemon is test-owned. This environment setting applies only inside the
	// test process and never changes the host's session bus.
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)
	connection, err := dbus.Dial(address)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if err := connection.Auth([]dbus.Auth{dbus.AuthExternal(strconv.Itoa(os.Getuid()))}); err != nil {
		t.Fatal(err)
	}
	if err := connection.Hello(); err != nil {
		t.Fatal(err)
	}
	if reply, err := connection.RequestName("org.freedesktop.systemd1", dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("request fake systemd name: %v, %v", reply, err)
	}
	manager := &disposableSystemdManager{conn: connection, calls: make(chan string, 1)}
	if err := connection.Export(manager, dbus.ObjectPath("/org/freedesktop/systemd1"), "org.freedesktop.systemd1.Manager"); err != nil {
		t.Fatal(err)
	}
	unitPath := dbus.ObjectPath("/org/freedesktop/systemd1/unit/" + systemddbus.PathBusEscape("demo.service"))
	if err := connection.Export(disposableUnitProperties{}, unitPath, "org.freedesktop.DBus.Properties"); err != nil {
		t.Fatal(err)
	}
	adapter := NewServiceActionAdapter()
	policy := ServicePolicy{CurrentUID: os.Getuid(), Allowed: map[string]bool{"user:demo.service": true}, Inspect: adapter.Inspect, Action: adapter.Action}
	if policy.CurrentUID == 0 {
		policy.CurrentUID = 1000 // This private fixture represents an unprivileged app.
	}
	request := ServiceRequest{Scope: "user", Operation: "stop", Name: "demo.service", ExpectedDescription: "Disposable demo", ExpectedFragmentPath: "/tmp/localops-disposable-demo.service", Confirmation: "STOP user:demo.service"}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	changed := request
	changed.ExpectedFragmentPath = "/tmp/different.service"
	if err := policy.Execute(ctx, changed); err == nil {
		t.Fatal("changed unit identity accepted")
	}
	invalid := request
	invalid.Confirmation = "yes"
	if err := policy.Execute(ctx, invalid); err == nil {
		t.Fatal("missing typed confirmation accepted")
	}
	if err := policy.Execute(ctx, request); err != nil {
		t.Fatal(err)
	}
	select {
	case call := <-manager.calls:
		if call != "demo.service:replace" {
			t.Fatalf("unexpected unit action %q", call)
		}
	default:
		t.Fatal("fake systemd manager received no stop request")
	}
}
