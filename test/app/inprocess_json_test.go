package app_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/internal/testjson"
)

func TestARunStartsNoTest2jsonProcessOnTheToolchainTheConverterReproduces(t *testing.T) {
	if !strings.HasPrefix(runtime.Version(), testjson.GoVersion) {
		t.Skipf("toolchain %s; the converter reproduces %s", runtime.Version(), testjson.GoVersion)
	}
	env(t)
	dir := repo(t)
	before := app.Test2jsonStarts()
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir())
	if code != 0 || strings.Count(out, "ok  \t") < 1 {
		t.Fatalf("run: code %d out %q err %q", code, out, errOut)
	}
	if n := app.Test2jsonStarts() - before; n != 0 {
		t.Fatalf("started %d test2json processes, want 0", n)
	}
}
