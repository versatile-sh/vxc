package app_test

import (
	"os"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/spawntrace"
)

func TestMain(m *testing.M) {
	spawntrace.Serve(os.Args)
	if len(os.Args) > 1 && os.Args[1] == "cacheprog" {
		os.Exit(app.CacheProg(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}
