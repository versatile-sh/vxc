package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestATestFindsTheToolsOfItsGoFirstOnPATH(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links")
	}
	dir := coverRepo(t, map[string]string{"go.mod": modOf, "p/p_test.go": "package p\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"path/filepath\"\n\t\"testing\"\n)\n\nfunc TestFmt(t *testing.T) {\n" +
		"\tif out, err := exec.Command(\"gofmt\", \"-l\", \".\").CombinedOutput(); err != nil {\n\t\tt.Fatal(err, string(out))\n\t}\n\tif d := os.Getenv(\"PWD\"); filepath.Base(d) != \"p\" {\n\t\tt.Fatal(\"PWD\", d)\n\t}\n}\n"})
	tools := t.TempDir()
	for _, name := range []string{"go", "git"} {
		at, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		if at, err = filepath.EvalSymlinks(at); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(at, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", tools)
	if code, out := goTest(t, dir, "./..."); code != 0 {
		t.Fatalf("go test: code %d\n%s", code, out)
	}
	if first, again, out := answers(t, dir); first != 0 || again != 0 {
		t.Errorf("codes %d and %d, go test passes\n%s", first, again, out)
	}
}

func TestAWrapperFromGOFLAGSStartsTheTests(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a shell script")
	}
	dir := coverRepo(t, map[string]string{"go.mod": modOf, "a_test.go": "package a\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestWrapped(t *testing.T) {\n\tif os.Getenv(\"WRAPPED\") == \"\" {\n\t\tt.Fatal(\"not started by the wrapper\")\n\t}\n}\n"})
	wrapper := filepath.Join(dir, "wrapper")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\nWRAPPED=1 exec \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOFLAGS", "-exec="+wrapper)
	for _, build := range []string{"go", "scheduled"} {
		if first, again, out := answers(t, dir, "-build", build); first != 0 || again != 0 {
			t.Errorf("%s: codes %d and %d, go test passes through -exec\n%s", build, first, again, out)
		}
	}
}
