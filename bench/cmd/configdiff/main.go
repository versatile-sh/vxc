// Command configdiff runs golangci-lint and vxlint with the same config over the corpora and reports where they differ.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/versatile-sh/vxc/bench/app/configdiff"
)

func main() {
	if err := configdiff.Main(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
