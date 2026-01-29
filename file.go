package proof

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s *Snapshotter) read(testName string) (*Snapshot, error) {
	path := filepath.Join(s.config.snapPath, testName)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))

	// Increase buffer in case snapshots are large
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	if !scanner.Scan() {
		return nil, errors.New("empty snapshot")
	}
	if strings.TrimSpace(scanner.Text()) != "---" {
		return nil, errors.New("snapshot missing opening ---")
	}

	meta := make(map[string]string)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			break
		}

		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("invalid header line: %q", line)
		}

		meta[strings.TrimSpace(key)] = strings.TrimSpace(val)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	var body strings.Builder
	first := true
	for scanner.Scan() {
		if !first {
			body.WriteByte('\n')
		}
		first = false
		body.WriteString(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return &Snapshot{
		Version:  meta["version"],
		Title:    meta["title"],
		File:     meta["file"],
		TestName: meta["test_name"],
		Body:     body.String(),
	}, nil
}

func (s *Snapshotter) write(snap *Snapshot) error {
	if err := os.MkdirAll(s.config.snapPath, 0o755); err != nil {
		return err
	}

	path := filepath.Join(s.config.snapPath, snap.TestName)

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	bw := bufio.NewWriter(f)
	defer bw.Flush()

	write := func(format string, args ...any) error {
		_, err := fmt.Fprintf(bw, format, args...)
		return err
	}

	if err := write("---\n"); err != nil {
		return err
	}

	if snap.Version != "" {
		if err := write("version: %s\n", snap.Version); err != nil {
			return err
		}
	}
	if snap.Title != "" {
		if err := write("title: %s\n", snap.Title); err != nil {
			return err
		}
	}
	if snap.File != "" {
		if err := write("file: %s\n", snap.File); err != nil {
			return err
		}
	}
	if snap.TestName != "" {
		if err := write("test_name: %s\n", snap.TestName); err != nil {
			return err
		}
	}

	if err := write("---\n"); err != nil {
		return err
	}

	if snap.Body != "" {
		if _, err := bw.WriteString(snap.Body); err != nil {
			return err
		}
		if _, err := bw.WriteString("\n"); err != nil {
			return err
		}
	}

	return bw.Flush()
}

func (s *Snapshotter) writeToPath(snap *Snapshot, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	bw := bufio.NewWriter(f)

	write := func(format string, args ...any) error {
		_, err := fmt.Fprintf(bw, format, args...)
		return err
	}

	if err := write("---\n"); err != nil {
		return err
	}
	if err := write("version: %s\n", snap.Version); err != nil {
		return err
	}
	if err := write("title: %s\n", snap.Title); err != nil {
		return err
	}
	if err := write("file: %s\n", snap.File); err != nil {
		return err
	}
	if err := write("testname: %s\n", snap.TestName); err != nil {
		return err
	}
	if err := write("---\n"); err != nil {
		return err
	}
	if _, err := bw.WriteString(snap.Body); err != nil {
		return err
	}
	if err := bw.Flush(); err != nil {
		return err
	}

	return nil
}
