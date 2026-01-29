package proof

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const sampleSnap = `---
version: 1.4.0
title: can find literal titles when calling ` + "`snap`" + `
file: ./test/snap_test.go
test_name: can_find_literal_titles_when_calling_snap_test
---
test data string
`

func TestReadSnap(t *testing.T) {
	dir := t.TempDir()

	// Seed snapshot file
	path := filepath.Join(dir, "test")
	if err := os.WriteFile(path, []byte(sampleSnap), 0644); err != nil {
		t.Fatalf("failed to seed snapshot: %v", err)
	}

	proof := NewSnapshotter(dir)

	snap, err := proof.read("test")
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if snap.Version != "1.4.0" {
		t.Errorf("Version = %q, want %q", snap.Version, "1.4.0")
	}
	if snap.Title != "can find literal titles when calling `snap`" {
		t.Errorf("Title = %q", snap.Title)
	}
	if snap.File != "./test/snap_test.go" {
		t.Errorf("File = %q", snap.File)
	}
	if snap.TestName != "can_find_literal_titles_when_calling_snap_test" {
		t.Errorf("TestName = %q", snap.TestName)
	}
	if snap.Body != "test data string" {
		t.Errorf("Body = %q", snap.Body)
	}
}

func TestWriteSnap(t *testing.T) {
	dir := t.TempDir()

	snap := &Snapshot{
		Version:  "1.4.0",
		Title:    "can find literal titles when calling `snap`",
		File:     "./test/snap_test.go",
		TestName: "can_find_literal_titles_when_calling_snap_test",
		Body:     "test data string",
	}

	proof := NewSnapshotter(dir)

	if err := proof.write(snap); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	path := filepath.Join(dir, snap.TestName)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read written snapshot: %v", err)
	}

	got := string(data)
	if got != sampleSnap {
		t.Errorf(
			"Write() output mismatch\n--- got ---\n%s\n--- want ---\n%s",
			got,
			sampleSnap,
		)
	}
}

func TestReadWriteRoundTrip(t *testing.T) {
	dir := t.TempDir()

	// Seed initial snapshot
	path := filepath.Join(dir, "test")
	if err := os.WriteFile(path, []byte(sampleSnap), 0644); err != nil {
		t.Fatalf("failed to seed snapshot: %v", err)
	}

	proof := NewSnapshotter(dir)

	original, err := proof.read("test")
	if err != nil {
		t.Fatalf("initial Read() failed: %v", err)
	}

	if err := proof.write(original); err != nil {
		t.Fatalf("Write() failed: %v", err)
	}

	roundTrip, err := proof.read("test")
	if err != nil {
		t.Fatalf("round-trip Read() failed: %v", err)
	}

	if !reflect.DeepEqual(roundTrip, original) {
		t.Errorf(
			"round-trip mismatch\noriginal: %+v\nroundTrip: %+v",
			original,
			roundTrip,
		)
	}
}
