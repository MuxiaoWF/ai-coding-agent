package filesystem

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const maxBufferSize = 1024 * 1024 // 1MB

// ReadResult holds the result of a file read operation.
type ReadResult struct {
	Content    string
	TotalLines int
}

// FileReader provides file reading capabilities.
type FileReader struct{}

// NewFileReader creates a new FileReader instance.
func NewFileReader() *FileReader { return &FileReader{} }

// ReadFile reads a file and returns its content. startLine/endLine are 0-based.
// start=0,end=0 means read the full file. endLine is exclusive.
func (r *FileReader) ReadFile(path string, startLine, endLine int) (*ReadResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %q: %w", path, err)
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, maxBufferSize), maxBufferSize)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read file %q: %w", path, err)
	}

	totalLines := len(lines)

	// Clamp ranges
	if startLine < 0 {
		startLine = 0
	}
	if endLine <= 0 || endLine > totalLines {
		endLine = totalLines
	}
	if startLine > endLine {
		startLine = endLine
	}

	selected := lines[startLine:endLine]
	content := strings.Join(selected, "\n") + "\n"

	return &ReadResult{
		Content:    content,
		TotalLines: totalLines,
	}, nil
}
