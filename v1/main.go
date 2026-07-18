// main.go
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"v1/internal/pipeline"
)

func main() {
	var (
		maxDepth int
		format   string
		showMeta bool
	)

	flag.IntVar(&maxDepth, "depth", -1, "Максимальная глубина рекурсии (-1 = без ограничений)")
	flag.StringVar(&format, "format", "md", "Формат вывода (md, txt, json)")
	flag.BoolVar(&showMeta, "meta", false, "Показывать метаданные (размер, дата создания)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: dirtree [OPTIONS] [DIRECTORY]\n")
		fmt.Fprintf(os.Stderr, "Рекурсивно отображает структуру директории.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  dirtree .\n")
		fmt.Fprintf(os.Stderr, "  dirtree --depth 3 /home/user\n")
		fmt.Fprintf(os.Stderr, "  dirtree --format json --meta .\n")
	}

	flag.Parse()

	rootDir := "."
	if flag.NArg() > 0 {
		rootDir = flag.Arg(0)
	}

	if maxDepth < -1 {
		fmt.Fprintf(os.Stderr, "Ошибка: глубина должна быть >= -1\n")
		os.Exit(1)
	}

	validFormats := map[string]bool{"md": true, "txt": true, "json": true}
	if !validFormats[format] {
		fmt.Fprintf(os.Stderr, "Ошибка: неподдерживаемый формат '%s'\n", format)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Fprintf(os.Stderr, "\nПолучен сигнал завершения...\n")
		cancel()
	}()

	p := pipeline.New(maxDepth, format, showMeta)
	if err := p.Run(ctx, rootDir); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}
}
