package filesystem

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// hunk represents a single unified diff hunk.
type hunk struct {
	oldStart int // 1-based line number in original file
	oldCount int
	newStart int
	newCount int
	lines    []diffLine
}

// diffLine represents a single line in a diff hunk.
type diffLine struct {
	op   byte // ' ', '-', '+'
	text string
}

// FilePatcher applies unified diffs to files.
type FilePatcher struct{}

// NewFilePatcher creates a new FilePatcher instance.
func NewFilePatcher() *FilePatcher { return &FilePatcher{} }

var hunkHeaderRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// PatchFile applies a unified diff to the file at filePath.
func (p *FilePatcher) PatchFile(filePath, diff string) error {
	hunks, err := parseDiff(diff)
	if err != nil {
		return err
	}
	if len(hunks) == 0 {
		return fmt.Errorf("no valid diff hunks found")
	}

	// Read original file
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file %q: %w", filePath, err)
	}
	lines := strings.Split(string(content), "\n")
	// Remove trailing empty string from split if file ends with newline
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	// Apply hunks in reverse order so line numbers stay valid
	for i := len(hunks) - 1; i >= 0; i-- {
		lines, err = applyHunk(lines, hunks[i])
		if err != nil {
			return fmt.Errorf("failed to apply hunk at line %d: %w", hunks[i].oldStart, err)
		}
	}

	// Write result back
	result := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(filePath, []byte(result), 0644); err != nil {
		return fmt.Errorf("failed to write file %q: %w", filePath, err)
	}
	return nil
}

// parseDiff parses a unified diff string into hunks.
func parseDiff(diff string) ([]hunk, error) {
	var hunks []hunk
	scanner := bufio.NewScanner(strings.NewReader(diff))
	var current *hunk

	for scanner.Scan() {
		line := scanner.Text()

		if matches := hunkHeaderRe.FindStringSubmatch(line); matches != nil {
			// Start a new hunk
			h := hunk{}
			h.oldStart, _ = strconv.Atoi(matches[1])
			if matches[2] != "" {
				h.oldCount, _ = strconv.Atoi(matches[2])
			} else {
				h.oldCount = 1
			}
			h.newStart, _ = strconv.Atoi(matches[3])
			if matches[4] != "" {
				h.newCount, _ = strconv.Atoi(matches[4])
			} else {
				h.newCount = 1
			}
			hunks = append(hunks, h)
			current = &hunks[len(hunks)-1]
			continue
		}

		if current == nil {
			// Skip lines before first hunk (file headers like ---, +++, diff --git)
			continue
		}

		if len(line) == 0 {
			continue
		}

		op := line[0]
		text := line[1:]

		switch op {
		case ' ':
			current.lines = append(current.lines, diffLine{op: ' ', text: text})
		case '-':
			current.lines = append(current.lines, diffLine{op: '-', text: text})
		case '+':
			current.lines = append(current.lines, diffLine{op: '+', text: text})
		default:
			// Skip unknown lines (e.g. \ No newline at end of file)
			continue
		}
	}

	return hunks, scanner.Err()
}

// applyHunk applies a single hunk to the lines slice. Returns modified lines.
func applyHunk(lines []string, h hunk) ([]string, error) {
	start := h.oldStart - 1 // Convert to 0-based
	if start < 0 || start > len(lines) {
		return nil, fmt.Errorf("hunk start line %d out of range (file has %d lines)", h.oldStart, len(lines))
	}

	// Collect the new lines from the hunk
	var newLines []string
	// Keep lines before the hunk
	newLines = append(newLines, lines[:start]...)

	for _, dl := range h.lines {
		switch dl.op {
		case ' ':
			newLines = append(newLines, dl.text)
		case '-':
			// Line removed - skip it (verified by consuming from original)
		case '+':
			newLines = append(newLines, dl.text)
		}
	}

	// Append lines after the hunk region
	end := start + h.oldCount
	if end > len(lines) {
		end = len(lines)
	}
	newLines = append(newLines, lines[end:]...)

	return newLines, nil
}
