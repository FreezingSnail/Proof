package main

import (
	"bufio"
	"fmt"
	"strings"
)

const (
	colorReset = "\033[0m"
	colorRed   = "\033[31m"
	colorGreen = "\033[32m"
	colorCyan  = "\033[36m"
)

// Extracts metadata lines (yaml header) from a snapshot file content
func extractMetadata(content string) map[string]string {
	meta := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(content))

	// Skip leading "---"
	if scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) != "---" {
			// no yaml header, return empty
			return meta
		}
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "---" || line == "" {
			// end of metadata block
			break
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			meta[key] = value
		}
	}
	return meta
}

// stripMetadata removes the metadata YAML header block from snapshot content.
// Assumes metadata is between `---` lines at the start.
func stripMetadata(content string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	var bodyLines []string

	inMeta := false
	startedMeta := false

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			if !startedMeta {
				startedMeta = true
				inMeta = true
				continue
			} else if inMeta {
				// end of metadata
				inMeta = false
				continue
			}
		}

		if !inMeta {
			bodyLines = append(bodyLines, line)
		}
	}
	return strings.Join(bodyLines, "\n")
}

func printMetadata(meta map[string]string) {
	fmt.Println(colorCyan + "=== Snapshot Metadata ===" + colorReset)
	for _, key := range []string{"testname", "title", "file", "version"} {
		if val, ok := meta[key]; ok {
			fmt.Printf("%-10s: %s\n", key, val)
		}
	}
	fmt.Println()
}

// Simple line diff with colors for removed (- red), added (+ green), unchanged lines (no color)
func showColoredDiff(oldText, newText string) {
	oldLines := strings.Split(oldText, "\n")
	newLines := strings.Split(newText, "\n")

	i, j := 0, 0
	for i < len(oldLines) || j < len(newLines) {
		if i < len(oldLines) && j < len(newLines) {
			if oldLines[i] == newLines[j] {
				fmt.Println("  " + oldLines[i])
				i++
				j++
			} else if !contains(newLines, oldLines[i]) {
				fmt.Println(colorRed + "- " + oldLines[i] + colorReset)
				i++
			} else if !contains(oldLines, newLines[j]) {
				fmt.Println(colorGreen + "+ " + newLines[j] + colorReset)
				j++
			} else {
				fmt.Println(colorRed + "- " + oldLines[i] + colorReset)
				fmt.Println(colorGreen + "+ " + newLines[j] + colorReset)
				i++
				j++
			}
		} else if i < len(oldLines) {
			fmt.Println(colorRed + "- " + oldLines[i] + colorReset)
			i++
		} else if j < len(newLines) {
			fmt.Println(colorGreen + "+ " + newLines[j] + colorReset)
			j++
		}
	}
}

func contains(lines []string, target string) bool {
	for _, line := range lines {
		if line == target {
			return true
		}
	}
	return false
}
