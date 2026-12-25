package storage

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

type ScanLimits struct {
	MaxEntries int
	MaxDepth   int
}

type ScanItem struct {
	Name  string `json:"name"`
	Bytes uint64 `json:"bytes"`
	Files int    `json:"files"`
}

type ScanResult struct {
	Items    []ScanItem `json:"items"`
	Entries  int        `json:"entries"`
	Complete bool       `json:"complete"`
}

// ScanHome reads metadata only. The opened root confines traversal to its tree;
// symlinks and other filesystems are skipped. Limits also apply to partial scans.
func ScanHome(ctx context.Context, home string, limits ScanLimits) (ScanResult, error) {
	if limits.MaxEntries < 1 || limits.MaxEntries > 10000 {
		limits.MaxEntries = 10000
	}
	if limits.MaxDepth < 1 || limits.MaxDepth > 4 {
		limits.MaxDepth = 4
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return ScanResult{}, err
	}
	defer root.Close()
	rootInfo, err := root.Stat(".")
	if err != nil {
		return ScanResult{}, err
	}
	rootStat, ok := rootInfo.Sys().(*syscall.Stat_t)
	if !ok {
		return ScanResult{}, syscall.EINVAL
	}
	result := ScanResult{Items: make([]ScanItem, 0), Complete: true}
	var visit func(string, int, *ScanItem) error
	visit = func(rel string, depth int, item *ScanItem) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		file, err := root.Open(rel)
		if err != nil {
			result.Complete = false
			return nil
		}
		defer file.Close()
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			names, readErr := file.Readdirnames(128)
			for _, name := range names {
				if err := ctx.Err(); err != nil {
					return err
				}
				if result.Entries >= limits.MaxEntries {
					result.Complete = false
					return nil
				}
				result.Entries++
				child := filepath.Join(rel, name)
				info, err := root.Lstat(child)
				if err != nil {
					result.Complete = false
					continue
				}
				if info.Mode()&os.ModeSymlink != 0 {
					continue
				}
				stat, ok := info.Sys().(*syscall.Stat_t)
				if !ok || stat.Dev != rootStat.Dev {
					continue
				}
				current := item
				if depth == 0 {
					result.Items = append(result.Items, ScanItem{Name: name})
					current = &result.Items[len(result.Items)-1]
				}
				if info.Mode().IsRegular() {
					current.Bytes += uint64(info.Size())
					current.Files++
				}
				if info.IsDir() {
					if depth+1 >= limits.MaxDepth {
						result.Complete = false
						continue
					}
					if err := visit(child, depth+1, current); err != nil {
						return err
					}
				}
			}
			if readErr == io.EOF {
				return nil
			}
			if readErr != nil {
				result.Complete = false
				return nil
			}
		}
	}
	if err := visit(".", 0, nil); err != nil {
		return ScanResult{}, err
	}
	return result, nil
}
