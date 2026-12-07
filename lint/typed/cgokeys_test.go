package typed_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
)

func TestCgoBatchKeysStayStableAfterTheCompileCheck(t *testing.T) {
	for _, tc := range []struct {
		name    string
		compile func(typed.GoList, context.Context, string, []string) (map[string][]string, error)
		edit    bool
	}{
		{name: "with tests", compile: typed.GoList.Compile},
		{name: "without tests", compile: typed.GoList.CompileWithoutTests},
		{name: "with tests and an unrelated edit", compile: typed.GoList.Compile, edit: true},
		{name: "without tests and an unrelated edit", compile: typed.GoList.CompileWithoutTests, edit: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CGO_ENABLED", "1")
			t.Setenv("GOCACHE", t.TempDir())
			compiles := cCompiles(t)
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
			writeFile(t, filepath.Join(dir, "c", "c.go"), "package c\n\n/*\n#include <stdlib.h>\n*/\nimport \"C\"\nimport \"unsafe\"\n\nfunc Free(p unsafe.Pointer) { C.free(p) }\n")
			writeFile(t, filepath.Join(dir, "c", "c_test.go"), "package c\n\nimport \"testing\"\n\nfunc TestFree(t *testing.T) { Free(nil) }\n")
			writeFile(t, filepath.Join(dir, "asm", "asm.go"), "package asm\n\nimport \"syscall\"\n\nfunc Pid() int { return syscall.Getpid() }\n")
			writeFile(t, filepath.Join(dir, "asm", "empty.s"), "")
			writeFile(t, filepath.Join(dir, "other", "other.go"), "package other\n\nfunc N() int { return 1 }\n")
			check := func() {
				t.Helper()
				cmd := exec.Command("go", "list", "-e", "-test", "-export", "-json=ImportPath,Error", "./asm")
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("compile check: %v\n%s", err, out)
				}
			}
			batch := func() map[string][]string {
				t.Helper()
				out, err := tc.compile(typed.GoList{}, t.Context(), dir, []string{"example.com/m/c"})
				if err != nil || len(out["example.com/m/c"]) == 0 {
					t.Fatalf("compiled %v, err %v", out, err)
				}
				return out
			}
			check()
			first := batch()
			cold := compiles()
			if cold == 0 {
				t.Fatal("the cold batch compiled no C file through CC, so the count proves nothing")
			}
			if tc.edit {
				writeFile(t, filepath.Join(dir, "other", "other.go"), "package other\n\nfunc N() int { return 2 }\n")
			}
			check()
			second := batch()
			if again := compiles() - cold; again != 0 {
				t.Errorf("the next run compiled %d C files again after the compile check; the cgo sources did not change", again)
			}
			for path, files := range first {
				if !slices.Equal(second[path], files) {
					t.Errorf("%s: the next run preprocessed other files:\nfirst  %v\nsecond %v", path, files, second[path])
				}
			}
		})
	}
}

func cCompiles(t *testing.T) func() int {
	t.Helper()
	needCCompiler(t)
	cc, err := exec.LookPath("gcc")
	if err != nil {
		cc, _ = exec.LookPath("cc")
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
