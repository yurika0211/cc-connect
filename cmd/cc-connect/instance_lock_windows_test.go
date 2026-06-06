//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsReadPIDFromLockFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".config.toml.lock")
	if err := os.WriteFile(path, []byte("12345\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if got := readPIDFromLockFile(path); got != 12345 {
		t.Fatalf("readPIDFromLockFile() = %d, want 12345", got)
	}
}

func TestWindowsReadPIDFromMissingLockFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".missing.lock")
	if got := readPIDFromLockFile(path); got != 0 {
		t.Fatalf("readPIDFromLockFile() = %d, want 0", got)
	}
}
