package app

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestAProgramNamedForAnotherPlatformStartsItsTests(t *testing.T) {
	dir := t.TempDir()
	env := environment{vars: []string{"PATH=" + dir}, scoped: true}
	other := map[string]string{"GOOS": "plan9", "GOARCH": "mips"}
	if why := wrapped(env, other); why != "" {
		t.Errorf("%q without such a program", why)
	}
	for _, name := range []string{"go_plan9_mips_exec", "go_" + runtime.GOOS + "_" + runtime.GOARCH + "_exec"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if why := wrapped(env, other); runtime.GOOS != "windows" && why != "go_plan9_mips_exec" {
		t.Errorf("%q with the program on PATH", why)
	}
	if why := wrapped(env, map[string]string{"GOOS": runtime.GOOS, "GOARCH": runtime.GOARCH}); why != "" {
		t.Errorf("%q for this platform, where go looks for none", why)
	}
}

func TestTheEnvironmentOfATestIsThatOfGoTest(t *testing.T) {
	sep := string(os.PathListSeparator)
	got := goTestEnv([]string{"A=1", "PATH=/x" + sep + "/y", "PWD=/elsewhere"}, "/go", "/m/p")
	want := []string{"A=1", "PATH=/x" + sep + "/y", "PWD=/elsewhere", "PATH=" + filepath.Join("/go", "bin") + sep + "/x" + sep + "/y", "PWD=/m/p"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
