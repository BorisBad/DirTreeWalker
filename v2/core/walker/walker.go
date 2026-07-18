package walker

import (
	"context"
	"os"
	"path/filepath"
	"v2/config"
	"v2/core/models"
)

type IWalker interface {
	Walk(ctx context.Context) (*models.Tree, error)
}

type Walker struct {
	cfg *config.AppConfig
}

func New(cfg *config.AppConfig) *Walker {
	return &Walker{cfg: cfg}
}

func (w *Walker) Walk(ctx context.Context) (*models.Tree, error) {
	absRoot, err := filepath.Abs(w.cfg.Directory)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, err
	}

	root := &models.Tree{
		Path:  absRoot,
		Name:  filepath.Base(absRoot),
		IsDir: info.IsDir(),
		Depth: 0,
		Info:  info,
	}

	if root.IsDir {
		children, truncated, err := w.walkRecursive(ctx, absRoot, 1)
		if err != nil {
			return nil, err
		}

		root.Children = children
		root.Truncated = truncated
	}

	return root, nil
}

func (w *Walker) walkRecursive(ctx context.Context, dir string, depth int) ([]*models.Tree, bool, error) {
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	default:
	}

	if w.cfg.MaxDepth != -1 && depth > w.cfg.MaxDepth {
		return nil, true, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return []*models.Tree{}, false, nil
	}

	var result []*models.Tree
	hasTruncated := false

	for _, entry := range entries {
		fullPath := filepath.Join(dir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		child := &models.Tree{
			Path:  fullPath,
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
			Depth: depth,
			Info:  info,
		}

		if entry.IsDir() {
			children, truncated, err := w.walkRecursive(ctx, fullPath, depth+1)
			if err != nil {
				return nil, false, err
			}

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
