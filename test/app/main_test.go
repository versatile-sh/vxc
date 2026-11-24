package app_test

import (
	"os"
	"testing"

	"github.com/versatile-sh/vxc/test/spawntrace"
)

func TestMain(m *testing.M) {
	spawntrace.Serve(os.Args)
	os.Exit(m.Run())
}
