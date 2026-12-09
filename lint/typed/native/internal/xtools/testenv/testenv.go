// Package testenv holds the few functions of x/tools internal/testenv that the copied tests call.
package testenv

import (
	"fmt"
	"go/build"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// Go1Point returns the minor version of the running Go toolchain, read from the release tags so that a devel toolchain counts as the release it is building.
func Go1Point() int {
	n, ok := releasePoint(build.Default.ReleaseTags)
	if !ok {
		panic("bad release tags")
	}
	return n
}

func releasePoint(tags []string) (int, bool) {
	for i := len(tags) - 1; i >= 0; i-- {
		var v int
		if _, err := fmt.Sscanf(tags[i], "go1.%d", &v); err == nil {
			return v, true
		}
	}
	return 0, false
}

// NeedsGo1Point fails the test when the running Go toolchain is older than 1.x.
func NeedsGo1Point(tb testing.TB, x int) {
	tb.Helper()
	if Go1Point() < x {
		tb.Fatalf("running Go version %q is older than the required 1.%d", runtime.Version(), x)
	}
}

// NeedsGoCommand1Point fails the test when the go command on the path is older than 1.x.
func NeedsGoCommand1Point(tb testing.TB, x int) {
	tb.Helper()
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		tb.Fatalf("the go command is not available: %v", err)
	}
	n, ok := releasePoint([]string{strings.TrimSpace(string(out))})
	if !ok || n < x {
		tb.Fatalf("go command version %q is older than the required 1.%d", strings.TrimSpace(string(out)), x)
	}
}

// NeedsGoBuild fails the test when the go tool is not on the path.
func NeedsGoBuild(tb testing.TB) {
	tb.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		tb.Fatal("the go tool is not available")
	}
}

// NeedsGoPackages fails the test when go/packages cannot run.
func NeedsGoPackages(tb testing.TB) {
	tb.Helper()
	NeedsGoBuild(tb)
}

// NeedsDefaultImporter fails the test when the default importer cannot find the standard library.
func NeedsDefaultImporter(tb testing.TB) {
	tb.Helper()
	NeedsGoBuild(tb)
}

// NeedsGoExperiment fails the test: the kept tests ask for an experiment on Go 1.23 only.
func NeedsGoExperiment(tb testing.TB, flag string) {
	tb.Helper()
	tb.Fatalf("GOEXPERIMENT=%s is not supported by the vxc test environment", flag)
}
