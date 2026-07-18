// internal/formatter/text.go
package formatter

import (
	"fmt"

	"v1/internal/walker"
)

func (f *Formatter) printText(root *walker.Entry) {
	fmt.Fprintf(f.output, "%s/\n", root.Name)
	for _, child := range root.Children {
		f.printTextTree(child, "")
	}
}

func (f *Formatter) printTextTree(entry *walker.Entry, indent string) {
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
