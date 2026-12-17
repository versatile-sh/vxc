package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var ownC = map[string]string{
	"go.mod":            "module example.com/m\n\ngo 1.24\n",
	"lib/lib.go":        "package lib\n\n/*\n#cgo CFLAGS: -DBASE=1 -I${SRCDIR}\n#include <near.h>\nint more(void);\n*/\nimport \"C\"\n\nfunc Sum() int { return int(C.BASE + C.NEAR + C.more()) }\n",
	"lib/near.h":        "#define NEAR 10\n",
	"lib/more.c":        "#include \"deep.h\"\nint more(void) { return DEEP; }\n",
	"lib/deep.h":        "#define DEEP 100\n",
	"lib/lib_test.go":   "package lib\n\nimport \"testing\"\n\nfunc TestSum(t *testing.T) {\n\tif Sum() != 111 {\n\t\tt.Fatal(Sum())\n\t}\n}\n",
	"user/user.go":      "package user\n\nimport \"example.com/m/lib\"\n\nfunc Twice() int { return 2 * lib.Sum() }\n",
	"user/user_test.go": "package user\n\nimport \"testing\"\n\nfunc TestTwice(t *testing.T) {\n\tif Twice() != 222 {\n\t\tt.Fatal(Twice())\n\t}\n}\n",
}

func needCC(t *testing.T) {
	t.Helper()
	t.Setenv("CGO_ENABLED", "1")
	out, err := exec.CommandContext(t.Context(), "go", "env", "CC").Output()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath(strings.TrimSpace(string(out))); err != nil {
		if os.Getenv("VXC_SKIP_CGO") != "" {
			t.Skip("no C compiler")
		}
		t.Fatalf("no C compiler, set VXC_SKIP_CGO to skip: %v", err)
	}
}

func TestAModuleWithItsOwnCIsReplayedWithoutALink(t *testing.T) {
	needCC(t)
	for _, build := range []string{"go", "scheduled"} {
		t.Run(build, func(t *testing.T) {
			dir := coverRepo(t, ownC)
			args := []string{"-all", "-build", build, "-vet-engine", "go", "-cache", t.TempDir(), "./..."}
			if code, out, errOut := run(t, dir, args...); code != 0 {
				t.Fatalf("code %d\n%s%s", code, out, errOut)
			}
			if code, out, built := builds(t, dir, args...); code != 0 || strings.Count(out, "(cached)") != 2 || built {
				t.Fatalf("second run: code %d, built %v\n%s", code, built, out)
			}
			for file, body := range map[string]string{
				"lib/near.h": "#define NEAR 20\n",
				"lib/deep.h": "#define DEEP 200\n",
				"lib/more.c": "int more(void) { return 1; }\n",
				"lib/lib.go": strings.Replace(ownC["lib/lib.go"], "-DBASE=1", "-DBASE=2", 1),
			} {
				write(t, dir, map[string]string{file: body})
				if code, out := goTest(t, dir, "./..."); code == 0 {
					t.Fatalf("go test passes with another %s\n%s", file, out)
				}
				if code, out, errOut := run(t, dir, args...); code == 0 {
					t.Errorf("another %s: ours passes where go test fails\n%s%s", file, out, errOut)
				}
				write(t, dir, map[string]string{file: ownC[file]})
				if code, out, errOut := run(t, dir, args...); code != 0 || strings.Count(out, "(cached)") != 2 {
					t.Errorf("%s as it was: code %d\n%s%s", file, code, out, errOut)
				}
			}
		})
	}
}

func builds(t *testing.T, dir string, args ...string) (code int, out string, built bool) {
	t.Helper()
	calls := goCalls(t)
	if err := exec.CommandContext(t.Context(), "go", "version").Run(); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run(t, dir, args...)
	return code, out + errOut, strings.Contains(errOut, " link ") || strings.Contains(calls(), "test -c ")
}

func TestAHeaderThatGoDoesNotCountNeverLeavesAPassBehind(t *testing.T) {
	needCC(t)
	for _, c := range []struct{ build, header, include string }{{"go", "inc/deep.h", "../inc/deep.h"}, {"scheduled", "lib/sub/deep.h", "sub/deep.h"}} {
		t.Run(c.build+" "+c.header, func(t *testing.T) {
			files := cloneFiles(ownC)
			delete(files, "lib/deep.h")
			files[c.header] = ownC["lib/deep.h"]
			files["lib/more.c"] = "#include \"" + c.include + "\"\nint more(void) { return DEEP; }\n"
			dir := coverRepo(t, files)
			freshVxtestCaches(t)
			args := []string{"-all", "-build", c.build, "-vet-engine", "go", "-cache", t.TempDir(), "./..."}
			if code, out, errOut := run(t, dir, args...); code != 0 {
				t.Fatalf("code %d\n%s%s", code, out, errOut)
			}
			write(t, dir, map[string]string{c.header: "#define DEEP 200\n"})
			run(t, dir, args...)
			t.Setenv("GOCACHE", t.TempDir())
			if code, out := goTest(t, dir, "./..."); code == 0 {
				t.Fatalf("go test passes with an empty cache\n%s", out)
			}
			if code, out, errOut := run(t, dir, args...); code == 0 {
				t.Errorf("go test fails with an empty cache and ours passes\n%s%s", out, errOut)
			}
		})
	}
}

func TestTheCCompilerAndItsFlagsAreInTheKeyOfAModuleWithItsOwnC(t *testing.T) {
	needCC(t)
	dir, cache := coverRepo(t, ownC), t.TempDir()
	args := []string{"-all", "-vet-engine", "go", "-cache", cache, "./..."}
	rebuilt := func() bool {
		t.Helper()
		code, out, first := builds(t, dir, args...)
		if code != 0 {
			t.Fatalf("code %d\n%s", code, out)
		}
		if _, out, again := builds(t, dir, args...); again {
			t.Fatalf("the run after it builds\n%s", out)
		}
		return first
	}
	if !rebuilt() {
		t.Fatal("the first run built nothing")
	}
	t.Setenv("CGO_CFLAGS", "-O1 -g")
	if !rebuilt() {
		t.Error("another CGO_CFLAGS was served from the kept binary")
	}
	real, err := exec.LookPath("gcc")
	if err != nil {
		t.Fatal("the wrapper needs gcc")
	}
	wrapper, version := filepath.Join(t.TempDir(), "cc"), filepath.Join(t.TempDir(), "version")
	script := "#!/bin/sh\ncase \" $* \" in *' -### '*) cat " + version + " >&2; exit 0 ;; esac\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(version, []byte("gcc version 13.1.0 (one)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC", wrapper)
	if !rebuilt() {
		t.Error("another CC was served from the kept binary")
	}
	if err := os.WriteFile(version, []byte("gcc version 14.1.0 (two)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !rebuilt() {
		t.Error("the compiler behind a wrapper has another version and its old binary was served")
	}
}

func TestAPackageWithCIsLeftToGoBeforeWeCompileIt(t *testing.T) {
	needCC(t)
	real, err := exec.LookPath("gcc")
	if err != nil {
		t.Fatal("the wrapper needs gcc")
	}
	log, wrapper := filepath.Join(t.TempDir(), "cc.log"), filepath.Join(t.TempDir(), "cc")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\necho \"$PWD $*\" >> "+log+"\nexec "+real+" \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC", wrapper)
	dir := coverRepo(t, ownC)
	freshVxtestCaches(t)
	code, out, errOut := run(t, dir, "-all", "-build", "scheduled", "-vet-engine", "go", "-cache", t.TempDir(), "./...")
	if code != 0 || strings.Count(out, "ok  ") != 2 {
		t.Fatalf("code %d\n%s%s", code, out, errOut)
	}
	compiled := 0
	for line := range strings.Lines(readText(t, log)) {
		if strings.Contains(line, " -c ") && strings.Contains(line, "more.c") {
			compiled++
			if strings.Contains(line, "/.native-") {
				t.Errorf("the C sources of a package that go builds were compiled by us too\n%s", line)
			}
		}
	}
	if compiled == 0 {
		t.Error("nobody compiled more.c")
	}
	write(t, dir, map[string]string{"lib/lib_test.go": "package lib\n\nimport \"testing\"\n\nfunc TestSum(t *testing.T) { undefined() }\n"})
	wantCode, want := goTest(t, dir, "./...")
	code, out, errOut = run(t, dir, "-all", "-build", "scheduled", "-vet-engine", "go", "-cache", t.TempDir(), "./...")
	if code != wantCode || strings.Join(verdictLines(t, out+errOut, false), "\n") != strings.Join(verdictLines(t, want, false), "\n") {
		t.Errorf("exit %d, go test exits %d\n%s%s\ngo test:\n%s", code, wantCode, out, errOut, want)
	}
}
