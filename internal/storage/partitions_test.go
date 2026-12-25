package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCollectPartitionsIncludesUnmountedDevicesAndNullableSize(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"sda", "sda1", "nvme0n1p1", "sdb1"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, values := range map[string]map[string]string{
		"sda1":      {"partition": "1\n", "size": "2048\n", "dev": "8:1\n"},
		"nvme0n1p1": {"partition": "1\n", "size": "0\n", "dev": "259:1\n"},
		"sdb1":      {"partition": "1\n", "dev": "8:17\n"},
	} {
		for file, value := range values {
			if err := os.WriteFile(filepath.Join(root, name, file), []byte(value), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	items, err := CollectPartitions(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[0].Name != "nvme0n1p1" || items[1].Name != "sda1" || items[2].Name != "sdb1" {
		t.Fatalf("partitions = %+v", items)
	}
	if items[0].SizeBytes == nil || *items[0].SizeBytes != 0 || items[1].SizeBytes == nil || *items[1].SizeBytes != 1048576 || items[2].SizeBytes != nil {
		t.Fatalf("partition sizes = %+v", items)
	}
	if items[1].Number != 1 || items[1].MajorMinor != "8:1" || items[1].Device != "/dev/sda1" {
		t.Fatalf("partition = %+v", items[1])
	}
}

func TestCollectPartitionsFailsWhenSysfsUnavailableOrCanceled(t *testing.T) {
	if _, err := CollectPartitions(context.Background(), filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("missing sysfs accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := CollectPartitions(ctx, t.TempDir()); err == nil {
		t.Fatal("canceled read accepted")
	}
}

func TestCollectPartitionsBoundsSysfsInput(t *testing.T) {
	root := t.TempDir()
	for index := range 513 {
		if err := os.Mkdir(filepath.Join(root, fmt.Sprintf("device-%03d", index)), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := CollectPartitions(context.Background(), root); err == nil {
		t.Fatal("excessive block entries accepted")
	}
	if _, err := readSmallSysfs(filepath.Join(root, "missing")); err == nil {
		t.Fatal("missing sysfs value accepted")
	}
	path := filepath.Join(root, "oversize")
	if err := os.WriteFile(path, []byte(strings.Repeat("9", 65)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readSmallSysfs(path); err == nil {
		t.Fatal("oversize sysfs value accepted")
	}
}
