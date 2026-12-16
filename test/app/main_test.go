package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/spawntrace"
)

func TestMain(m *testing.M) {
	spawntrace.Serve(os.Args)
	if len(os.Args) > 1 && os.Args[1] == "cacheprog" {
		os.Exit(app.CacheProg(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	dir, err := os.MkdirTemp("", "vxtest-vet-")
	if err != nil {
		panic(err)
	}
	os.Setenv("VXTEST_VET_CACHE", dir)
	os.Setenv("VXTEST_VXLINT", filepath.Join(dir, "no-vxlint"))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
