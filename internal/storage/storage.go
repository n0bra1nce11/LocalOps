package storage

import (
	"bufio"
	"context"
	"errors"
	"math"
	"os"
	"strconv"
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
	IO         *IO    `json:"io"`
}

// IO holds cumulative device counters since boot. A nil value means unavailable.
type IO struct {
	Reads      uint64 `json:"reads"`
	ReadBytes  uint64 `json:"read_bytes"`
	Writes     uint64 `json:"writes"`
	WriteBytes uint64 `json:"write_bytes"`
}

type UsageFunc func(string) (Usage, error)

func Collect(ctx context.Context, mountInfoPath string, usage UsageFunc) ([]Mount, error) {
	return collect(ctx, mountInfoPath, usage, nil)
}

// CollectWithIO joins local mount devices to /proc/diskstats by major:minor.
// Missing or inaccessible diskstats leaves IO nil without hiding mount usage.
func CollectWithIO(ctx context.Context, mountInfoPath, diskstatsPath string, usage UsageFunc) ([]Mount, error) {
	io, err := readDiskstats(ctx, diskstatsPath)
	if err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return collect(ctx, mountInfoPath, usage, io)
}

func collect(ctx context.Context, mountInfoPath string, usage UsageFunc, io map[string]IO) ([]Mount, error) {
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
		if counters, ok := io[left[2]]; ok {
			mount.IO = &counters
		}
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

func readDiskstats(ctx context.Context, path string) (map[string]IO, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	result := make(map[string]IO)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 {
			continue
		}
		major, e1 := strconv.ParseUint(fields[0], 10, 32)
		minor, e2 := strconv.ParseUint(fields[1], 10, 32)
		reads, e3 := strconv.ParseUint(fields[3], 10, 64)
		readSectors, e4 := strconv.ParseUint(fields[5], 10, 64)
		writes, e5 := strconv.ParseUint(fields[7], 10, 64)
		writeSectors, e6 := strconv.ParseUint(fields[9], 10, 64)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || e6 != nil || readSectors > math.MaxUint64/512 || writeSectors > math.MaxUint64/512 {
			continue
		}
		result[strconv.FormatUint(major, 10)+":"+strconv.FormatUint(minor, 10)] = IO{Reads: reads, ReadBytes: readSectors * 512, Writes: writes, WriteBytes: writeSectors * 512}
	}
	return result, scanner.Err()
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
