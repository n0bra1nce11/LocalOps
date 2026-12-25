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

func TestCollectWithIOMapsDeviceCountersAndPreservesUnavailable(t *testing.T) {
	dir := t.TempDir()
	mounts := filepath.Join(dir, "mountinfo")
	stats := filepath.Join(dir, "diskstats")
	if err := os.WriteFile(mounts, []byte("21 1 8:1 / / rw - ext4 /dev/sda1 rw\n22 1 8:2 / /data rw - ext4 /dev/sda2 rw\n23 1 0:42 / /tmp rw - tmpfs tmpfs rw\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stats, []byte("   8 1 sda1 2 0 4 0 3 0 6 0 0 0 0 0\n   8 2 sda2 0 0 0 0 0 0 0 0 0 0 0 0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	items, err := CollectWithIO(context.Background(), mounts, stats, func(string) (Usage, error) { return Usage{}, nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[0].IO == nil || items[0].IO.ReadBytes != 2048 || items[0].IO.WriteBytes != 3072 || items[0].IO.Reads != 2 || items[0].IO.Writes != 3 {
		t.Fatalf("first: %+v", items)
	}
	if items[1].IO == nil || items[1].IO.ReadBytes != 0 || items[1].IO.WriteBytes != 0 {
		t.Fatalf("zero counters: %+v", items[1])
	}
	if items[2].IO != nil {
		t.Fatalf("tmpfs I/O should be unavailable: %+v", items[2])
	}
	items, err = CollectWithIO(context.Background(), mounts, filepath.Join(dir, "absent"), nil)
	if err != nil || items[0].IO != nil {
		t.Fatalf("missing diskstats: %+v %v", items, err)
	}
}

func TestCollectWithIOSkipsInvalidAndOverflowingCounters(t *testing.T) {
	dir := t.TempDir()
	mounts := filepath.Join(dir, "mountinfo")
	stats := filepath.Join(dir, "diskstats")
	if err := os.WriteFile(mounts, []byte("21 1 8:1 / / rw - ext4 /dev/sda1 rw\n"), 0600); err != nil { t.Fatal(err) }
	for _, row := range []string{
		"8 1 sda1 1 0 bad 0 1 0 2 0\n",
		"8 1 sda1 1 0 36028797018963968 0 1 0 2 0\n",
	} {
		if err := os.WriteFile(stats, []byte(row), 0600); err != nil { t.Fatal(err) }
		items, err := CollectWithIO(context.Background(), mounts, stats, nil)
		if err != nil || len(items) != 1 || items[0].IO != nil { t.Fatalf("invalid row %q: %+v %v", row, items, err) }
	}
}
