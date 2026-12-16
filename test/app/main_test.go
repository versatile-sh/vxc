package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
)

func TestMain(m *testing.M) {
	if handled, code := app.Serve(os.Args, os.Stdout, os.Stderr); handled {
		os.Exit(code)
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
