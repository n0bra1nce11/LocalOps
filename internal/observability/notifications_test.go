package observability

import (
	"context"
	"testing"
)

func TestDesktopNotifierUsesBoundedGenericText(t *testing.T) {
	calls := 0
	notifier := DesktopNotifier{Send: func(_ context.Context, title, body string) error {
		calls++
		if title != "LocalOps alert" || body != "A service failed. Open LocalOps for details." {
			t.Fatalf("notification text: %q %q", title, body)
		}
		return nil
	}}
	if err := notifier.Notify(context.Background(), Alert{Rule: "service_failed", Target: "secret.service", State: "firing"}); err != nil || calls != 1 {
		t.Fatalf("notify: %v %d", err, calls)
	}
}
