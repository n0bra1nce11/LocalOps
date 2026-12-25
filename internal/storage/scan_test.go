package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanHomeCountsFilesAndSkipsSymlinks(t *testing.T) {
	home := t.TempDir()
	outside := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "project"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "project", "a.txt"), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "secret"), make([]byte, 100), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(home, "project", "link")); err != nil {
		t.Fatal(err)
	}
	result, err := ScanHome(context.Background(), home, ScanLimits{MaxEntries: 100, MaxDepth: 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 || result.Items[0].Name != "project" || result.Items[0].Bytes != 5 || result.Items[0].Files != 1 || !result.Complete {
		t.Fatalf("result = %+v", result)
	}
}

func TestScanHomeIsBoundedAndCancellable(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"a", "b", "c"} {
		if err := os.WriteFile(filepath.Join(home, name), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	result, err := ScanHome(context.Background(), home, ScanLimits{MaxEntries: 2, MaxDepth: 2})
	if err != nil || result.Complete || result.Entries != 2 {
		t.Fatalf("bounded result = %+v %v", result, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ScanHome(ctx, home, ScanLimits{MaxEntries: 100, MaxDepth: 4}); err != context.Canceled {
		t.Fatalf("cancel = %v", err)
	}
}
