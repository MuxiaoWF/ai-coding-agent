package search

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// SearchResult holds a single regex match within a file.
type SearchResult struct {
	FilePath    string
	LineNumber  int
	LineContent string
}

// Searcher provides regex-based file search capabilities.
type Searcher struct{}

// NewSearcher creates a new Searcher instance.
func NewSearcher() *Searcher { return &Searcher{} }

// SearchFiles walks the directory, matches files against fileGlob, and scans
// each matching file line-by-line for the regex pattern. LineNumber is 1-based.
func (s *Searcher) SearchFiles(directory, pattern, fileGlob string) ([]SearchResult, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern %q: %w", pattern, err)
	}

	var results []SearchResult

	err = filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip hidden directories and common non-source directories
		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "node_modules" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}

		// Match file name against glob
		matched, err := filepath.Match(fileGlob, info.Name())
		if err != nil {
			return fmt.Errorf("invalid glob pattern %q: %w", fileGlob, err)
		}
		if !matched {
			return nil
		}

		// Scan file line by line
		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to open file %q: %w", path, err)
		}
		defer f.Close()

		scanner := bufio.NewScanner(f)
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			if re.MatchString(line) {
				results = append(results, SearchResult{
					FilePath:    path,
					LineNumber:  lineNum,
					LineContent: line,
				})
			}
		}
		return scanner.Err()
	})

	if err != nil {
		return nil, err
	}
	return results, nil
}
