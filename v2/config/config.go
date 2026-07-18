package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

const (
	Text     Format = "text"
	Json     Format = "json"
	Markdown Format = "md"
)

type (
	Format string

	AppConfig struct {
		MaxDepth  int    `yaml:"max_depth"`
		Format    Format `yaml:"format"`
		Meta      string `yaml:"meta"`
		Directory string `yaml:"directory"`
		Config    string `yaml:"config"`
	}
)

func (s *Format) String() string {
	return string(*s)
}

func (s *Format) Set(value string) error {
	switch value {
	case "md", "json", "text":
		*s = Format(value)
		return nil
	default:
		return fmt.Errorf("invalid format: %s. Valid: pending, active, completed", value)
	}
}

func (s *Format) Type() string {
	return "format"
}

func PrintDefaults(flags *pflag.FlagSet) {
	flags.PrintDefaults()
}

func NewConfig() (*AppConfig, *pflag.FlagSet) {
	cfg := AppConfig{}
	flags := pflag.NewFlagSet("app", pflag.ContinueOnError)

	flags.IntVarP(&cfg.MaxDepth, "max_depth", "M", -1, "Максимальная глубина рекурсии (-1 = без ограничений)")
	flags.VarP(&cfg.Format, "format", "F", "Формат вывода (md, json, text)")
	flags.StringVarP(&cfg.Meta, "info", "I", "", "собираемая мета файлов") // TODO rework in future
	flags.StringVarP(&cfg.Directory, "dir", "D", ".", "Директория")
	flags.StringVarP(&cfg.Config, "config", "C", "..", "Имя файла конфига")

	// TODO may be rework later
	pflag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  myapp [flags]\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		PrintDefaults(flags)
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  myapp --status active\n")
		fmt.Fprintf(os.Stderr, "  myapp -s completed -v\n")
	}

	return &cfg, flags
}

func ParseFlags(flags *pflag.FlagSet) error {
	if err := flags.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			os.Exit(0)
		}

		return fmt.Errorf("flag parsing error: %w", err)
	}

	return nil
}

func (cfg *AppConfig) ReadYaml() error {
	yamlFile, err := os.ReadFile(cfg.Config)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(yamlFile, &cfg)
}
