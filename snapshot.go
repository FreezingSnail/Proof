package proof

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
)

type Snapshot struct {
	Version  string
	Title    string
	File     string
	TestName string
	Body     string
}

type snapConfig struct {
	snapPath string
	repoRoot string
}

type Snapshotter struct {
	config snapConfig
	mu     sync.Mutex
	seen   map[string]struct{}
}

func NewSnapshotter(snapPath string) *Snapshotter {
	root, _ := findRepoRootFromWD()

	return &Snapshotter{
		config: snapConfig{
			snapPath: snapPath,
			repoRoot: root,
		},
		seen: make(map[string]struct{}),
	}
}

func (s *Snapshotter) Snap(t *testing.T, name, data string) {
	t.Helper()

	snapName := sanitizeTestName(name)

	s.mu.Lock()
	if _, exists := s.seen[snapName]; exists {
		t.Fatalf("duplicate snapshot name %q detected in this test run", snapName)
	} else {
		s.seen[snapName] = struct{}{}
	}
	s.mu.Unlock()

	snap := &Snapshot{
		Version:  FormatVersion,
		Title:    name,
		File:     testFile(t),
		TestName: snapName,
		Body:     data,
	}

	existing, err := s.read(snap.Name())
	if err != nil && !os.IsNotExist(err) {
		t.Errorf("failed to read snapshot: %v", err)
		return
	}

	if os.IsNotExist(err) || existing.Body != snap.Body {
		// Always write .new snapshot file for review
		newSnapPath := s.config.snapPath + "/" + snap.Name() + ".new"
		if err := s.writeToPath(snap, newSnapPath); err != nil {
			t.Errorf("failed to write new snapshot: %v", err)
		}
		return
	}

	if existing.Body != snap.Body {
		// Write .new snapshot for review
		newSnapFile := snap.Name() + ".new"
		err := os.MkdirAll(filepath.Dir(newSnapFile), 0o755)
		if err != nil {
			t.Errorf("failed to create directory for new snapshot: %v", err)
		} else {
			err := os.WriteFile(newSnapFile, []byte(data), 0o644)
			if err != nil {
				t.Errorf("failed to write new snapshot file %q: %v", newSnapFile, err)
			}
		}

		t.Errorf(
			"snapshot mismatch for %s (test %s) in file %s\n\n--- expected ---\n%s\n\n--- got ---\n%s\n\n",
			name, snap.TestName, snap.File,
			existing.Body,
			snap.Body,
		)
	}
}

func testFile(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(2)
	if !ok {
		return "unknown"
	}

	root, err := findRepoRoot(filepath.Dir(file))
	if err != nil {
		// fallback: base filename only
		return filepath.Base(file)
	}

	rel, err := filepath.Rel(root, file)
	if err != nil {
		return filepath.Base(file)
	}

	return "./" + filepath.ToSlash(rel)
}

func findRepoRoot(start string) (string, error) {
	dir := start

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("repo root not found")
		}

		dir = parent
	}
}

func findRepoRootFromWD() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("repo root not found")
		}
		dir = parent
	}
}

func sanitizeTestName(name string) string {
	name = strings.ToLower(name)
	name = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(name, "_")
	return strings.Trim(name, "_")
}

func (s *Snapshot) Name() string {
	return s.TestName
}
