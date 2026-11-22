// Command vxbench is the vxc developer tool: the benchmark runner and the probes.
package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/versatile-sh/vxc/bench/app"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Println("vxbench", moduleVersion())
		return
	}
	if err := app.Bench(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
