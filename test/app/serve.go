package app

import (
	"context"
	"io"
	"os"
	"sync/atomic"

	"github.com/versatile-sh/vxc/test/spawntrace"
)

const (
	linkWorkWord = "vxtest-linkwork"
	linkToolWord = "vxtest-linktool"
	cacheWord    = "cacheprog"
)

var served atomic.Bool

// Serve runs first in the main of every program that calls Test. It does the work of a helper that Test started from this executable and
// returns its exit code, or lets Test start such helpers; without it a traced command runs untraced and no binary is patched.
func Serve(args []string, stdout, stderr io.Writer) (handled bool, code int) {
	spawntrace.Serve(args)
	served.Store(true)
	if len(args) < 3 {
		return false, 0
	}
	switch args[1] {
	case linkWorkWord:
		return true, LinkWork(context.Background(), args[2:], stderr)
	case linkToolWord:
		return true, LinkTool(context.Background(), "", args[2:], stdout, stderr)
	case cacheWord:
		if args[2] == "-dir" {
			return true, CacheProg(args[2:], os.Stdin, stdout, stderr)
		}
	}
	return false, 0
}
