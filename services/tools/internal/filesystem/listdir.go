package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
)

// Entry represents a file or directory.
type Entry struct {
	Name  string
	Path  string
	IsDir bool
}

// DirLister provides directory listing capabilities.
type DirLister struct{}

// NewDirLister creates a new DirLister instance.
func NewDirLister() *DirLister { return &DirLister{} }

// List returns the entries in a directory, sorted with directories first.
func (d *DirLister) List(dirPath string) ([]Entry, error) {
	abs, err := filepath.Abs(dirPath)
	if err != nil {
		return nil, fmt.Errorf("invalid path %q: %w", dirPath, err)
	}

	dirEntries, err := os.ReadDir(abs)
	if err != nil {
		return nil, fmt.Errorf("cannot read directory %q: %w", abs, err)
	}

	entries := make([]Entry, 0, len(dirEntries))
	for _, e := range dirEntries {
		// Skip hidden files/dirs
		if e.Name()[0] == '.' {
			continue
		}
		entries = append(entries, Entry{
			Name:  e.Name(),
			Path:  filepath.Join(abs, e.Name()),
			IsDir: e.IsDir(),
		})
	}

	return entries, nil
}
