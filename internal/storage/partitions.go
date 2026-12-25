package storage

import (
	"context"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Partition struct {
	Name       string  `json:"name"`
	Device     string  `json:"device"`
	Number     uint64  `json:"number"`
	MajorMinor string  `json:"major_minor"`
	SizeBytes  *uint64 `json:"size_bytes"`
}

// CollectPartitions reads local block partitions from sysfs. It includes
// unmounted partitions and never guesses a size for an unreadable device.
func CollectPartitions(ctx context.Context, classBlockPath string) ([]Partition, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(classBlockPath)
	if err != nil {
		return nil, err
	}
	if len(entries) > 512 {
		return nil, errors.New("too many block devices")
	}
	items := make([]Partition, 0)
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		root := filepath.Join(classBlockPath, entry.Name())
		numberText, err := readSmallSysfs(filepath.Join(root, "partition"))
		if errors.Is(err, os.ErrNotExist) {
			continue // Whole disk, not a partition.
		}
		if err != nil {
			return nil, err
		}
		number, err := strconv.ParseUint(numberText, 10, 64)
		if err != nil || number == 0 {
			continue
		}
		item := Partition{Name: entry.Name(), Device: "/dev/" + entry.Name(), Number: number}
		if raw, err := readSmallSysfs(filepath.Join(root, "dev")); err == nil {
			parts := strings.Split(raw, ":")
			if len(parts) == 2 {
				_, majorErr := strconv.ParseUint(parts[0], 10, 32)
				_, minorErr := strconv.ParseUint(parts[1], 10, 32)
				if majorErr == nil && minorErr == nil {
					item.MajorMinor = raw
				}
			}
		}
		if raw, err := readSmallSysfs(filepath.Join(root, "size")); err == nil {
			if sectors, err := strconv.ParseUint(raw, 10, 64); err == nil && sectors <= math.MaxUint64/512 {
				bytes := sectors * 512
				item.SizeBytes = &bytes
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func readSmallSysfs(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 65))
	if err != nil {
		return "", err
	}
	if len(data) > 64 {
		return "", errors.New("sysfs value too large")
	}
	return strings.TrimSpace(string(data)), nil
}
