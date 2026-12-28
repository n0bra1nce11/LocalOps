package observability

import (
	"bufio"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

type fakeNotifications struct{ seen chan string }

func (f *fakeNotifications) Notify(_ string, _ uint32, _ string, title, body string, _ []string, _ map[string]dbus.Variant, _ int32) (uint32, *dbus.Error) {
	f.seen <- title + "|" + body
	return 1, nil
}
func TestSessionNotificationUsesPrivateFakeBus(t *testing.T) {
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("dbus-daemon unavailable")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := exec.CommandContext(ctx, "dbus-daemon", "--session", "--nofork", "--print-address=1")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	address, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(address))
	conn, err := dbus.SessionBusPrivate()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.Auth(nil); err != nil {
		t.Fatal(err)
	}
	if err := conn.Hello(); err != nil {
		t.Fatal(err)
	}
	fake := &fakeNotifications{seen: make(chan string, 1)}
	if err := conn.Export(fake, dbus.ObjectPath("/org/freedesktop/Notifications"), "org.freedesktop.Notifications"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.RequestName("org.freedesktop.Notifications", dbus.NameFlagDoNotQueue); err != nil {
		t.Fatal(err)
	}
	callCtx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	if err := (DesktopNotifier{}).Notify(callCtx, Alert{Rule: "disk_high", Target: "private", State: "firing"}); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-fake.seen:
		if !strings.Contains(got, "Disk usage is high") || strings.Contains(got, "private") {
			t.Fatalf("text %q", got)
		}
	case <-callCtx.Done():
		t.Fatal("fake notification not called")
	}
}
