package services

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestJournalReaderUsesFixedArgumentsAndValidatesTarget(t *testing.T) {
	called := 0
	reader := JournalReader{Run: func(_ context.Context, args []string) (string, bool, error) {
		called++
		want := []string{"--no-pager", "--quiet", "--output=short-iso", "--lines=200", "--user", "--unit=demo.service"}
		if len(args) != len(want) {
			t.Fatalf("args=%v", args)
		}
		for i := range want {
			if args[i] != want[i] {
				t.Fatalf("args=%v", args)
			}
		}
		return "hello\n", false, nil
	}}
	for _, target := range []struct{ scope, name string }{{"bad", "demo.service"}, {"user", "-evil.service"}, {"user", "../demo.service"}, {"user", "demo.timer"}} {
		if _, err := reader.Read(context.Background(), target.scope, target.name); err == nil {
			t.Fatalf("accepted %v", target)
		}
	}
	if called != 0 {
		t.Fatalf("called=%d", called)
	}
	got, err := reader.Read(context.Background(), "user", "demo.service")
	if err != nil || got.Text != "hello\n" || got.Truncated || called != 1 {
		t.Fatalf("logs=%+v err=%v called=%d", got, err, called)
	}
}

func TestJournalReaderCapsTextAndPropagatesPermissionFailure(t *testing.T) {
	reader := JournalReader{Run: func(context.Context, []string) (string, bool, error) { return strings.Repeat("x", 65537), true, nil }}
	got, err := reader.Read(context.Background(), "system", "demo.service")
	if err != nil || !got.Truncated || len(got.Text) > 65536 {
		t.Fatalf("logs=%+v err=%v", got, err)
	}
	reader.Run = func(context.Context, []string) (string, bool, error) {
		return "", false, errors.New("permission denied")
	}
	if _, err := reader.Read(context.Background(), "system", "demo.service"); err == nil {
		t.Fatal("denial ignored")
	}
}

func TestJournalOutputWriterStopsAt64KiB(t *testing.T) {
	w := &cappedWriter{}
	n, err := w.Write([]byte(strings.Repeat("x", 65537)))
	if n != 65536 || !errors.Is(err, io.ErrShortWrite) || len(w.data) != 65536 || !w.truncated {
		t.Fatalf("write=%d err=%v len=%d truncated=%v", n, err, len(w.data), w.truncated)
	}
}
