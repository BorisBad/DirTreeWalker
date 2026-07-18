package formatter

import (
	"fmt"
	"io"
	"os"

	"v2/config"
	"v2/core/models"
)

type IFormatetr interface {
	Print(root *models.Entity) error
}

type Formatter struct {
	cfg    *config.AppConfig
	output io.Writer
}

func New(cfg *config.AppConfig) IFormatetr {
	return &Formatter{
		cfg:    cfg,
		output: os.Stdout, // TODO add to cfg later
	}
}

func (f *Formatter) Print(root *models.Entity) error {
	switch f.cfg.Format {
	case config.Markdown:
		f.printMarkdown(root)
	case "txt":
		f.printText(root)
	case "json":
		f.printJSON(root)
	default:
		f.printMarkdown(root)
	}
	return nil
}

func (f *Formatter) printJSON(root *models.Entity) {
	fmt.Fprintf(f.output, "{\n")
	fmt.Fprintf(f.output, "  \"name\": \"%s\",\n", root.Name)
	fmt.Fprintf(f.output, "  \"type\": \"directory\",\n")
	fmt.Fprintf(f.output, "  \"children\": [\n")
	f.printJSONTree(root, "    ")
	fmt.Fprintf(f.output, "  ]\n")
	fmt.Fprintf(f.output, "}\n")
}

func (f *Formatter) printJSONTree(entry *models.Entity, indent string) {
	for i, child := range entry.Children {
		fmt.Fprintf(f.output, "%s{\n", indent)
		fmt.Fprintf(f.output, "%s  \"name\": \"%s\",\n", indent, child.Name)
		if child.IsDir {
			fmt.Fprintf(f.output, "%s  \"type\": \"directory\",\n", indent)
			if child.Truncated {
				fmt.Fprintf(f.output, "%s  \"truncated\": true,\n", indent)
			}
			fmt.Fprintf(f.output, "%s  \"children\": [\n", indent)
			f.printJSONTree(child, indent+"    ")
			fmt.Fprintf(f.output, "%s  ]\n", indent)
		} else {
			fmt.Fprintf(f.output, "%s  \"type\": \"file\",\n", indent)
			fmt.Fprintf(f.output, "%s  \"size\": %d\n", indent, child.Size)
		}
		if i < len(entry.Children)-1 {
			fmt.Fprintf(f.output, "%s},\n", indent)
		} else {
			fmt.Fprintf(f.output, "%s}\n", indent)
		}
	}
}

func (f *Formatter) printMarkdown(root *models.Entity) {
	fmt.Fprintf(f.output, "# Структура директории: `%s`\n\n", root.Name)
	fmt.Fprintf(f.output, "```\n")
	f.printMarkdownTree(root, "", true)
	fmt.Fprintf(f.output, "```\n")
}

func (f *Formatter) printMarkdownTree(entry *models.Entity, prefix string, isLast bool) {
	if entry.Depth == 0 {
		fmt.Fprintf(f.output, "%s/\n", entry.Name)
		for i, child := range entry.Children {
			f.printMarkdownTree(child, "", i == len(entry.Children)-1)
		}
		return
	}

	connector := "├── "
	if isLast {
		connector = "└── "
	}

	suffix := ""
	if entry.IsDir {
		if entry.Truncated {
			suffix = "/ [...]"
		} else {
			suffix = "/"
		}
	}

	fmt.Fprintf(f.output, "%s%s%s%s\n", prefix, connector, entry.Name, suffix)

	if entry.IsDir && entry.Children != nil {
		newPrefix := prefix
		if isLast {
			newPrefix += "    "
		} else {
			newPrefix += "│   "
		}
		for i, child := range entry.Children {
			f.printMarkdownTree(child, newPrefix, i == len(entry.Children)-1)
		}
	}
}

func (f *Formatter) printText(root *models.Entity) {
	fmt.Fprintf(f.output, "%s/\n", root.Name)
	for _, child := range root.Children {
		f.printTextTree(child, "")
	}
}

func (f *Formatter) printTextTree(entry *models.Entity, indent string) {
	prefix := indent + "  "
	fmt.Fprintf(f.output, "%s%s", prefix, entry.Name)
	if entry.IsDir {
		if entry.Truncated {
			fmt.Fprintf(f.output, "/ [...]\n")
		} else {
			fmt.Fprintf(f.output, "/\n")
		}
		for _, child := range entry.Children {
			f.printTextTree(child, prefix)
		}
	} else {
		fmt.Fprintf(f.output, "\n")
	}
}
