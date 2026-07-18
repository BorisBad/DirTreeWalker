// internal/walker/depth_control.go
package walker

import (
	"context"
	"fmt"
)

type DepthExceededError struct {
	MaxDepth    int
	CurrentPath string
}

func (e *DepthExceededError) Error() string {
	return fmt.Sprintf("достигнута максимальная глубина рекурсии (%d) на пути: %s", e.MaxDepth, e.CurrentPath)
}

func WalkWithDepthLimit(ctx context.Context, w *Walker, root string, maxDepth int) (*Entry, error) {
	result, err := w.Walk(ctx, root)
	if err != nil {
		if _, ok := err.(*DepthExceededError); ok {
			return result, err
		}
		return nil, err
	}
	return result, nil
}
