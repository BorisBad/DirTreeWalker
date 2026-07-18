// internal/formatter/formatter.go
package formatter

import (
	"io"
	"os"

	"v1/internal/walker"
)

type Formatter struct {
	Format string
	output io.Writer
}

func New(format string) *Formatter {
	return &Formatter{
		Format: format,
		output: os.Stdout,
	}
}

func (f *Formatter) Print(root *walker.Entry) error {
	switch f.Format {
	case "md":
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
