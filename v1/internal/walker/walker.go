// internal/walker/walker.go
package walker

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
)

type Entry struct {
	Path      string
	Name      string
	IsDir     bool
	Depth     int
	Info      fs.FileInfo
	Children  []*Entry
	Truncated bool
}

type Walker struct {
	MaxDepth int
}

func New(maxDepth int) *Walker {
	return &Walker{MaxDepth: maxDepth}
}

func (w *Walker) Walk(ctx context.Context, root string) (*Entry, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, err
	}

	rootEntry := &Entry{
		Path:  absRoot,
		Name:  filepath.Base(absRoot),
		IsDir: info.IsDir(),
		Depth: 0,
		Info:  info,
	}

	if rootEntry.IsDir {
		children, _, err := w.walkRecursive(ctx, absRoot, 1)
		if err != nil {
			return nil, err
		}
		rootEntry.Children = children
	}

	return rootEntry, nil
}

func (w *Walker) walkRecursive(ctx context.Context, dir string, depth int) ([]*Entry, bool, error) {
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	default:
	}

	if w.MaxDepth != -1 && depth > w.MaxDepth {
		return nil, true, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return []*Entry{}, false, nil
	}

	var result []*Entry
	hasTruncated := false

	for _, entry := range entries {
		fullPath := filepath.Join(dir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		child := &Entry{
			Path:  fullPath,
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
			Depth: depth,
			Info:  info,
		}

		if entry.IsDir() {
			children, truncated, _ := w.walkRecursive(ctx, fullPath, depth+1)
			if truncated {
				child.Truncated = true
				hasTruncated = true
			}
			if children != nil {
				child.Children = children
			}
		}

		result = append(result, child)
	}

	return result, hasTruncated, nil
}
