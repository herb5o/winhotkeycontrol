package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyWithoutOverwriting(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "old", ".state"), filepath.Join(root, "new")
	for _, dir := range []string{src, dst} {
		if err := os.MkdirAll(filepath.Join(dir, "snapshots"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{"journal.jsonl", filepath.Join("snapshots", "20261205-062744.json")} {
		if err := os.WriteFile(filepath.Join(src, rel), []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrateLegacy(src, dst); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"journal.jsonl", filepath.Join("snapshots", "20261205-062744.json")} {
		data, err := os.ReadFile(filepath.Join(dst, rel))
		if err != nil || string(data) != "original" {
			t.Fatalf("migration %s = %q, %v", rel, data, err)
		}
	}
	if err := os.WriteFile(filepath.Join(src, "journal.jsonl"), []byte("old updated"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := migrateLegacy(src, dst); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "journal.jsonl"))
	if err != nil || string(data) != "original" {
		t.Fatalf("overwrote active state: %q, %v", data, err)
	}
}

func TestPortablePath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "portable"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	state, err := prepareDataDir(dir, nil)
	if err != nil || state != filepath.Join(dir, ".state") {
		t.Fatalf("portable: %s, %v", state, err)
	}
	if _, err := os.Stat(filepath.Join(state, "snapshots")); err != nil {
		t.Fatal(err)
	}
}
