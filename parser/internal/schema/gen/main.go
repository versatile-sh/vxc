// Command gen writes the files generated from the node schema; run it from the parser module's directory.
package main

import (
	"fmt"
	"os"

	"github.com/versatile-sh/vxc/parser/internal/schema"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	files, err := schema.Generate()
	if err != nil {
		return err
	}
	for path, src := range files {
		if err := os.WriteFile(path, src, 0o600); err != nil {
			return err
		}
	}
	return nil
}
