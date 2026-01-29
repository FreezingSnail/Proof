package proof

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnap_FirstRunCreatesNewSnapshotFile(t *testing.T) {
	dir := t.TempDir()
	snapper := NewSnapshotter(dir)

	const snapName = "first_run"
	const snapBody = "hello world"

	// Snap should create a .new snapshot file since no snapshot exists yet
	snapper.Snap(t, snapName, snapBody)

	snapPath := filepath.Join(dir, sanitizeTestName(snapName))
	newSnapPath := snapPath + ".new"

	// The original snapshot file should NOT exist yet
	if _, err := os.Stat(snapPath); err == nil {
		t.Errorf("did not expect snapshot file to exist yet at %q", snapPath)
	} else if !os.IsNotExist(err) {
		t.Fatalf("unexpected error checking snapshot file: %v", err)
	}

	// The .new file should exist
	data, err := os.ReadFile(newSnapPath)
	if err != nil {
		t.Fatalf("expected .new snapshot file but got error: %v", err)
	}

	if !strings.Contains(string(data), snapBody) {
		t.Errorf(".new snapshot file content mismatch, want %q inside file", snapBody)
	}
}
