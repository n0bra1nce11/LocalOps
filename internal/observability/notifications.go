package observability

import (
	"context"
	"errors"

	"github.com/godbus/dbus/v5"
)

// DesktopNotifier calls only the standard notification method on the current
// user's session bus. It never invokes a shell or changes host permissions.
type DesktopNotifier struct {
	Send func(context.Context, string, string) error
}

func (n DesktopNotifier) Notify(ctx context.Context, a Alert) error {
	if a.State != "firing" {
		return nil
	}
	body := "A local condition needs attention. Open LocalOps for details."
	switch a.Rule {
	case "disk_high":
		body = "Disk usage is high. Open LocalOps for details."
	case "service_failed":
		body = "A service failed. Open LocalOps for details."
	case "container_unhealthy":
		body = "A container is unhealthy. Open LocalOps for details."
	case "port_new":
		body = "A new local listening port was detected. Open LocalOps for details."
	}
	send := n.Send
	if send == nil {
		send = SendSessionNotification
	}
	return send(ctx, "LocalOps alert", body)
}
func SendSessionNotification(ctx context.Context, title, body string) error {
	conn, err := dbus.SessionBusPrivateNoAutoStartup()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.Auth(nil); err != nil {
		return err
	}
	if err := conn.Hello(); err != nil {
		return err
	}
	call := conn.Object("org.freedesktop.Notifications", dbus.ObjectPath("/org/freedesktop/Notifications")).CallWithContext(ctx, "org.freedesktop.Notifications.Notify", 0, "LocalOps", uint32(0), "dialog-warning", title, body, []string{}, map[string]dbus.Variant{}, int32(5000))
	if call.Err != nil {
		return call.Err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(call.Body) != 1 {
		return errors.New("invalid notification response")
	}
	return nil
}
