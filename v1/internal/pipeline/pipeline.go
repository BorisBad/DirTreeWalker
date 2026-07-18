// internal/pipeline/pipeline.go
package pipeline

import (
	"context"
	"fmt"

	"v1/internal/formatter"
	"v1/internal/metadata"
	"v1/internal/walker"
)

type Pipeline struct {
	walker    *walker.Walker
	collector *metadata.Collector
	formatter *formatter.Formatter
}

func New(maxDepth int, format string, showMeta bool) *Pipeline {
	return &Pipeline{
		walker:    walker.New(maxDepth),
		collector: metadata.New(showMeta),
		formatter: formatter.New(format),
	}
}

func (p *Pipeline) Run(ctx context.Context, rootDir string) error {
	tree, err := p.walker.Walk(ctx, rootDir)
	if err != nil {
		return fmt.Errorf("ошибка обхода: %w", err)
	}

	_ = p.collector.Collect(tree.Info, tree.Path)

	if err := p.formatter.Print(tree); err != nil {
		return fmt.Errorf("ошибка вывода: %w", err)
	}

	return nil
}
