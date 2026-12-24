package network

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCollectInterfaceCountersAndRates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dev")
	write := func(rx, tx string) {
		t.Helper()
		data := "Inter-| Receive | Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n lo: " + rx + " 0 0 0 0 0 0 0 " + tx + " 0 0 0 0 0 0 0\n"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("1000", "2000")
	c := New(path, func() ([]InterfaceInfo, error) {
		return []InterfaceInfo{{Name: "lo", Up: true, Addresses: []string{"127.0.0.1/8", "::1/128"}}}, nil
	})
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }
	items, err := c.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "lo" || items[0].Status != "up" || items[0].ReceivedBytes != 1000 || items[0].TransmittedBytes != 2000 || len(items[0].Addresses) != 2 {
		t.Fatalf("items=%+v", items)
	}
	if items[0].DownloadBytesPerSecond != nil {
		t.Fatal("first rate must be unavailable")
	}
	now = now.Add(2 * time.Second)
	write("3000", "5000")
	items, err = c.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if items[0].DownloadBytesPerSecond == nil || *items[0].DownloadBytesPerSecond != 1000 || items[0].UploadBytesPerSecond == nil || *items[0].UploadBytesPerSecond != 1500 {
		t.Fatalf("rates=%+v", items[0])
	}
}

func TestCollectRejectsMissingCounters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dev")
	if err := os.WriteFile(path, []byte("bad\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := New(path, func() ([]InterfaceInfo, error) { return nil, nil }).List(context.Background()); err == nil {
		t.Fatal("bad table accepted")
	}
}
