// internal/formatter/json.go
package formatter

import (
	"fmt"

	"v1/internal/walker"
)

func (f *Formatter) printJSON(root *walker.Entry) {
	fmt.Fprintf(f.output, "{\n")
	fmt.Fprintf(f.output, "  \"name\": \"%s\",\n", root.Name)
	fmt.Fprintf(f.output, "  \"type\": \"directory\",\n")
	fmt.Fprintf(f.output, "  \"children\": [\n")
	f.printJSONTree(root, "    ")
	fmt.Fprintf(f.output, "  ]\n")
	fmt.Fprintf(f.output, "}\n")
}

func (f *Formatter) printJSONTree(entry *walker.Entry, indent string) {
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
			fmt.Fprintf(f.output, "%s  \"size\": %d\n", indent, child.Info.Size())
		}
		if i < len(entry.Children)-1 {
			fmt.Fprintf(f.output, "%s},\n", indent)
		} else {
			fmt.Fprintf(f.output, "%s}\n", indent)
		}
	}
}
