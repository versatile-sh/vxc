package app_test

import (
	"os"
	"testing"

	"github.com/versatile-sh/vxc/test/spawntrace"
)

func TestMain(m *testing.M) {
	spawntrace.Serve(os.Args)
	dir, err := os.MkdirTemp("", "vxtest-vet-")
	if err != nil {
		panic(err)
	}
	os.Setenv("VXTEST_VET_CACHE", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
