package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func prepareDataDir(exeDir string, args []string) (string, error) {
	legacy := filepath.Join(exeDir, ".state")
	portable := slices.Contains(args, "--portable")
	if !portable {
		info, err := os.Stat(filepath.Join(exeDir, "portable"))
		if err == nil {
			portable = !info.IsDir()
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	dir := legacy
	if !portable {
		root, err := os.UserCacheDir() // %LocalAppData% on Windows.
		if err != nil {
			return "", err
		}
		dir = filepath.Join(root, "winhotkeyctl")
		if err := migrateLegacy(legacy, dir); err != nil {
			return "", fmt.Errorf("迁移旧版状态: %w", err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "snapshots"), 0700); err != nil {
		return "", fmt.Errorf("初始化数据目录 %s: %w", dir, err)
	}
	return dir, nil
}

// Stage the migration beside its destination so active state is never half copied.
func migrateLegacy(legacy, dst string) error {
	entries, err := os.ReadDir(dst)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	dstExists := err == nil
	if len(entries) != 0 {
		// Our own empty snapshots directory is not existing user data.
		if len(entries) != 1 || entries[0].Name() != "snapshots" || !entries[0].IsDir() {
			return nil
		}
		snaps, err := os.ReadDir(filepath.Join(dst, "snapshots"))
		if err != nil {
			return err
		}
		if len(snaps) != 0 {
			return nil
		}
	}

	files := []string{}
	if info, err := os.Lstat(filepath.Join(legacy, "journal.jsonl")); err == nil {
		if info.Mode().IsRegular() {
			files = append(files, "journal.jsonl")
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	oldSnapshots, err := os.ReadDir(filepath.Join(legacy, "snapshots"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, entry := range oldSnapshots {
		if entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			files = append(files, filepath.Join("snapshots", entry.Name()))
		}
	}
	if len(files) == 0 {
		return nil
	}

	parent := filepath.Dir(dst)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".winhotkeyctl-migrate-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := os.Mkdir(filepath.Join(stage, "snapshots"), 0700); err != nil {
		return err
	}
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(legacy, rel))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stage, rel), data, 0600); err != nil {
			return err
		}
	}
	if len(entries) == 1 {
		if err := os.Remove(filepath.Join(dst, "snapshots")); err != nil {
			return err
		}
	}
	if dstExists {
		// Remove only a still-empty directory; never overwrite newly written data.
		if err := os.Remove(dst); err != nil {
			return err
		}
	}
	return os.Rename(stage, dst)
}
