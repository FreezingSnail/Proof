package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	path := flag.String("path", ".", "root directory to scan for .snap.new files")
	autoAccept := flag.Bool("yes", false, "accept all snapshot updates automatically")
	autoReject := flag.Bool("no", false, "reject all snapshot updates automatically")
	flag.Parse()

	if *autoAccept && *autoReject {
		fmt.Println("Cannot use --yes and --no together")
		os.Exit(1)
	}

	newFiles := []string{}
	err := filepath.WalkDir(*path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".new") {
			newFiles = append(newFiles, path)
		}
		return nil
	})
	if err != nil {
		fmt.Printf("Error scanning directory: %v\n", err)
		os.Exit(1)
	}

	if len(newFiles) == 0 {
		fmt.Println("No .new snapshot files found.")
		return
	}

	for _, newFile := range newFiles {
		snapFile := strings.TrimSuffix(newFile, ".new")

		fmt.Printf("\nSnapshot update found:\n  New: %s\n  Current: %s\n\n", newFile, snapFile)

		newContent, err := os.ReadFile(newFile)
		if err != nil {
			fmt.Printf("Failed to read %s: %v\n", newFile, err)
			continue
		}

		currentContent, err := os.ReadFile(snapFile)
		if err != nil {
			fmt.Printf("Failed to read %s: %v\n", snapFile, err)
			currentContent = []byte{}
		}
		meta := extractMetadata(string(currentContent))
		printMetadata(meta)

		fmt.Println(colorCyan + "=== Snapshot Diff ===" + colorReset)

		oldBody := stripMetadata(string(currentContent))
		newBody := stripMetadata(string(newContent))

		showColoredDiff(oldBody, newBody)

		var choice string
		if *autoAccept {
			choice = "y"
		} else if *autoReject {
			choice = "n"
		} else {
			choice = promptUser()
		}

		switch choice {
		case "y":
			err = os.WriteFile(snapFile, newContent, 0644)
			if err != nil {
				fmt.Printf("Failed to overwrite %s: %v\n", snapFile, err)
				continue
			}
			err = os.Remove(newFile)
			if err != nil {
				fmt.Printf("Failed to delete %s: %v\n", newFile, err)
			} else {
				fmt.Printf("Updated snapshot %s\n", snapFile)
			}
		case "n":
			err = os.Remove(newFile)
			if err != nil {
				fmt.Printf("Failed to delete %s: %v\n", newFile, err)
			} else {
				fmt.Printf("Rejected update, deleted %s\n", newFile)
			}
		case "s":
			fmt.Printf("Skipped %s, .new file left for future review\n", newFile)
		}
	}
}

func promptUser() string {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Accept update? (y), reject (n), or skip (s): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))
		if input == "y" || input == "n" || input == "s" {
			return input
		}
		fmt.Println("Please enter 'y' (accept), 'n' (reject), or 's' (skip).")
	}
}
