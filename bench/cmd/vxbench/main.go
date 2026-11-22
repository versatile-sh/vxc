// Command vxbench is the vxc developer tool: the benchmark runner and the probes.
package main

import (
	"fmt"
	"os"

	"github.com/versatile-sh/vxc/bench/app"
)

func main() {
	if err := app.Bench(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
