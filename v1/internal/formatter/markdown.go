// internal/formatter/markdown.go
package formatter

import (
	"fmt"

	"v1/internal/walker"
)

func (f *Formatter) printMarkdown(root *walker.Entry) {
	fmt.Fprintf(f.output, "# Структура директории: `%s`\n\n", root.Name)
	fmt.Fprintf(f.output, "```\n")
	f.printMarkdownTree(root, "", true)
	fmt.Fprintf(f.output, "```\n")
}

func (f *Formatter) printMarkdownTree(entry *walker.Entry, prefix string, isLast bool) {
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
