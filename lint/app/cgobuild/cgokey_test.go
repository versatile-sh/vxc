package cgobuild_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

const (
	cgoKeyC     = "package c\n\n/*\n#include <stdlib.h>\n*/\nimport \"C\"\nimport \"unsafe\"\n\nfunc Free(p unsafe.Pointer) { C.free(p) }\n"
	cgoKeyAsm   = "package asm\n\nimport \"syscall\"\n\nfunc Pid() int { return syscall.Getpid() }\n"
	cgoKeyOther = "package other\n\nfunc N() int { return 1 }\n"
)

func TestASecondRunRegeneratesNoCgoAfterTheCompileCheckBuiltArchives(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit bool
	}{
		{name: "unchanged tree"},
		{name: "unrelated edit", edit: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CGO_ENABLED", "1")
			t.Setenv("GOCACHE", t.TempDir())
			compiles := countCCompiles(t)
			recorded := vxlinttest.RecordedCalls(t, "")
			calls := func() []string { return slices.DeleteFunc(recorded(), func(l string) bool { return l == "" }) }
			dir, cache := t.TempDir(), t.TempDir()
			vxlinttest.Write(t, dir, map[string]string{
				"go.mod":         "module example.com/m\n\ngo 1.22\n",
				"c/c.go":         cgoKeyC,
				"asm/asm.go":     cgoKeyAsm,
				"asm/empty.s":    "",
				"other/other.go": cgoKeyOther,
			})
			t.Chdir(dir)
			run := func() []string {
				t.Helper()
				before := len(calls())
				var o, e strings.Builder
				if code := (app.Tool{Host: typedhost.Host{}}).Main("vxlint", []string{"-delegate=false", "-no-config", "-rules", "none", "-cache-dir", cache, "-typed", "govet", "./..."}, &o, &e); code != 0 {
					t.Fatalf("exit %d\n%s\n%s", code, o.String(), e.String())
				}
				return calls()[before:]
			}
			probe := func(when string) {
				t.Helper()
				before := compiles()
				cmd := exec.Command("go", "list", "-e", "-compiled", "-json=CompiledGoFiles", "./c")
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("probe: %v\n%s", err, out)
				}
				if n := compiles() - before; n != 0 {
					t.Errorf("after the %s run the cgo key of the non-standard batch moved: preprocessing it again compiled %d C files", when, n)
				}
			}
			first := run()
			cold := compiles()
			if cold == 0 {
				t.Fatal("the cold run compiled no C file through CC, so the count proves nothing")
			}
			probe("first")
			cold = compiles()
			if tc.edit {
				vxlinttest.Write(t, dir, map[string]string{"other/other.go": strings.Replace(cgoKeyOther, "1", "2", 1)})
			}
			second := run()
			if again := compiles() - cold; again != 0 {
				t.Errorf("the second run compiled %d C files again; the cgo sources did not change", again)
			}
			probe("second")
			for _, r := range [][]string{first, second} {
				export := slices.IndexFunc(r, func(l string) bool { return strings.Contains(l, "-export") })
				cgo := slices.IndexFunc(r, func(l string) bool { return strings.Contains(l, "-compiled") })
				if export < 0 || cgo < 0 || export > cgo {
					t.Errorf("the imports of the cgo package must be built before it is preprocessed:\n%s", strings.Join(r, "\n"))
				}
				for _, l := range r {
					if strings.Contains(l, "-export") && slices.Contains(strings.Fields(l), "example.com/m/c") {
						t.Errorf("the cgo package itself was built, which compiles all of its C: %s", l)
					}
				}
				if n := len(slices.DeleteFunc(slices.Clone(r), func(l string) bool { return !strings.Contains(l, "SysoFiles") })); n != 1 {
					t.Errorf("%d wide listings in one run, want 1:\n%s", n, strings.Join(r, "\n"))
				}
			}
		})
	}
}

func countCCompiles(t *testing.T) func() int {
	t.Helper()
	cc, err := exec.LookPath("gcc")
	if err != nil {
		if cc, err = exec.LookPath("cc"); err != nil {
			if os.Getenv("VXC_SKIP_CGO_TESTS") != "" {
				t.Skip("no C compiler")
			}
			t.Fatal("no C compiler: install gcc, or set VXC_SKIP_CGO_TESTS=1")
		}
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "compiles")
	wrapper := filepath.Join(dir, "cc")
	script := "#!/bin/sh\nfor a in \"$@\"; do\n  case \"$a\" in *.c) echo \"$a\" >>'" + log + "'; break ;; esac\ndone\nexec '" + cc + "' \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CC", wrapper)
	return func() int {
		data, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return bytes.Count(data, []byte("\n"))
	}
}
