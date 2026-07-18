package main

import (
	"context"

	"fmt"
	"os"
	"os/signal"
	"syscall"

	config "v2/config"
	"v2/core/formatter"
	"v2/core/mapping"

	"v2/core/walker"
	"v2/pkg/utils"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Fprintf(os.Stderr, "\nПолучен сигнал завершения...\n")
		cancel()
	}()

	cfg, flags := config.NewConfig()

	err := config.ParseFlags(flags)
	if err != nil {
		panic(fmt.Sprintf("Failed to read flags %v", err))
	}

	if cfg.Config != "" {
		cfg.ReadYaml()
	}

	if cfg.Directory == "" {
		cfg.Directory = "."
	}

	if cfg.MaxDepth < -1 {
		panic("Ошибка: глубина должна быть >= -1\n")
	}

	// TOOD rework?
	// validFormats := map[string]bool{"md": true, "txt": true, "json": true}
	// if !validFormats[format] {
	// 	fmt.Fprintf(os.Stderr, "Ошибка: неподдерживаемый формат '%s'\n", format)
	// 	os.Exit(1)
	// }

	walker := walker.New(cfg)
	formatter := formatter.New(cfg)

	root, err := walker.Walk(ctx)
	if err != nil {
		panic(fmt.Sprintf("Failed to walk directory %v", err))
	}

	if err := formatter.Print(
		utils.MapTree(
			root,
			"Children",
			mapping.MapEntity,
		),
	); err != nil {
		panic(fmt.Sprintf("ошибка вывода: %v", err))
	}
}
