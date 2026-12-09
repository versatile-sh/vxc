package cgobuild_test

import (
	"os"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func TestMain(m *testing.M) {
	os.Exit(vxlinttest.RunWithPrivateCache(m))
}
