// Command vxcorpus selects a corpus of real Go modules and runs the vxc tools and their peers over it.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/versatile-sh/vxc/bench/app/corpus"
)

func main() {
	if err := corpus.Main(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
