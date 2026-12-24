package storage

import (
	"bufio"
	"context"
	"errors"
	"os"
	"strings"
	"syscall"
)

type Usage struct {
	TotalBytes     uint64  `json:"total_bytes"`
	UsedBytes      uint64  `json:"used_bytes"`
	AvailableBytes uint64  `json:"available_bytes"`
	Percent        float64 `json:"percent"`
}

type Mount struct {
	Source     string `json:"source"`
	Filesystem string `json:"filesystem"`
	MountPoint string `json:"mount_point"`
	Status     string `json:"status"`
	Usage      *Usage `json:"usage"`
}

type UsageFunc func(string) (Usage, error)

func Collect(ctx context.Context, mountInfoPath string, usage UsageFunc) ([]Mount, error) {
	file, err := os.Open(mountInfoPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	mounts := make([]Mount, 0)
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		parts := strings.SplitN(scanner.Text(), " - ", 2)
		if len(parts) != 2 {
			return nil, errors.New("malformed mountinfo")
		}
		left, right := strings.Fields(parts[0]), strings.Fields(parts[1])
		if len(left) < 5 || len(right) < 2 {
			return nil, errors.New("malformed mountinfo")
		}
		mount := Mount{Source: unescape(right[1]), Filesystem: right[0], MountPoint: unescape(left[4]), Status: "available"}
		if usage == nil {
			mount.Status = "unavailable"
		} else if value, err := usage(mount.MountPoint); err != nil {
			mount.Status = "unavailable"
		} else {
			mount.Usage = &value
		}
		mounts = append(mounts, mount)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return mounts, nil
}

func RealUsage(mount string) (Usage, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(mount, &stat); err != nil {
		return Usage{}, err
	}
	if stat.Bsize <= 0 || stat.Bfree > stat.Blocks {
		return Usage{}, errors.New("invalid filesystem statistics")
	}
	block := uint64(stat.Bsize)
	total := stat.Blocks * block
	used := (stat.Blocks - stat.Bfree) * block
	available := stat.Bavail * block
	percent := float64(0)
	if total > 0 {
		percent = 100 * float64(used) / float64(total)
	}
	return Usage{TotalBytes: total, UsedBytes: used, AvailableBytes: available, Percent: percent}, nil
}

func unescape(value string) string {
	replacer := strings.NewReplacer(`\040`, ` `, `\011`, `\t`, `\012`, `\n`, `\134`, `\`)
	return replacer.Replace(value)
}
