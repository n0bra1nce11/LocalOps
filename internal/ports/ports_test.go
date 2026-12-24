package ports

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCollectLocalSocketsAndAccessibleOwner(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "net"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "net", "tcp"), []byte("sl local_address rem_address st tx_queue rx_queue tr tm->when retrnsmt uid timeout inode\n 0: 0100007F:2694 00000000:0000 0A 0:0 0:0 0 1000 0 12345\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "net", "udp"), []byte("sl local_address rem_address st tx_queue rx_queue tr tm->when retrnsmt uid timeout inode\n 0: 00000000:0035 00000000:0000 07 0:0 0:0 0 1000 0 67890\n"), 0600); err != nil {
		t.Fatal(err)
	}
	fd := filepath.Join(root, "42", "fd")
	if err := os.MkdirAll(fd, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("socket:[12345]", filepath.Join(fd, "3")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "42", "comm"), []byte("dev-server\n"), 0600); err != nil {
		t.Fatal(err)
	}
	sockets, err := Collect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(sockets) != 2 {
		t.Fatalf("socket count = %d: %+v", len(sockets), sockets)
	}
	if sockets[0].Port != 53 || sockets[0].Protocol != "udp" || sockets[0].Binding != "non_loopback" || sockets[0].PID != nil {
		t.Fatalf("UDP = %+v", sockets[0])
	}
	if sockets[1].Port != 9876 || sockets[1].Protocol != "tcp" || sockets[1].Address != "127.0.0.1" || sockets[1].State != "LISTEN" || sockets[1].Binding != "loopback" {
		t.Fatalf("TCP = %+v", sockets[1])
	}
	if sockets[1].PID == nil || *sockets[1].PID != 42 || sockets[1].ProcessName == nil || *sockets[1].ProcessName != "dev-server" {
		t.Fatalf("owner = %+v", sockets[1])
	}
}

func TestCollectMissingProcNetIsUnavailable(t *testing.T) {
	if _, err := Collect(context.Background(), t.TempDir()); err == nil {
		t.Fatal("missing proc net accepted")
	}
}
