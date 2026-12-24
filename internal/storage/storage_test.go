package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCollectMountsWithUsageAndUnavailableState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mountinfo")
	data := "21 1 8:1 / / rw,relatime - ext4 /dev/sda1 rw\n22 1 8:2 / /mnt/data\\040drive rw,relatime - ext4 /dev/sdb1 rw\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	items, err := Collect(context.Background(), path, func(mount string) (Usage, error) {
		if mount == "/" {
			return Usage{TotalBytes: 1000, UsedBytes: 400, AvailableBytes: 500, Percent: 40}, nil
		}
		return Usage{}, errors.New("permission denied")
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("mount count = %d", len(items))
	}
	if items[0].MountPoint != "/" || items[0].Filesystem != "ext4" || items[0].Source != "/dev/sda1" || items[0].Usage == nil || items[0].Usage.Percent != 40 {
		t.Fatalf("root = %+v", items[0])
	}
	if items[1].MountPoint != "/mnt/data drive" || items[1].Usage != nil || items[1].Status != "unavailable" {
		t.Fatalf("second mount = %+v", items[1])
	}
}

func TestCollectRejectsMalformedMountInfo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mountinfo")
	if err := os.WriteFile(path, []byte("bad row\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Collect(context.Background(), path, func(string) (Usage, error) { return Usage{}, nil }); err == nil {
		t.Fatal("malformed mount accepted")
	}
}
