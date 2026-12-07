package optionparity

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/bench/conformance"
)

func TestCrashFindsEveryPanicVxlintPrints(t *testing.T) {
	quotedPanic := `level=error msg="Running error: context loading failed: failed to load packages: err: exit status 2: stderr: ` +
		strings.Trim(strconv.Quote("# example.com/m\npanic: runtime error: index out of range\n\ngoroutine 1 [running]:\n"), `"`) + `"`
	newer := `example.com/m: cannot import "example.com/dep" (unstable iexport format version 9), export data is newer version - update tool`
	for _, c := range []struct {
		stderr string
		exit   int
		want   string
	}{
		{"example.com/m/gfree: wrapcheck: panic: type parameter bound more than once\ngoroutine 371 [running]:", 3, "panic: type parameter bound more than once"},
		{"panic: runtime error: index out of range\n\ngoroutine 1 [running]:", 2, "panic: runtime error: index out of range"},
		{"fatal error: concurrent map writes", 2, "fatal error: concurrent map writes"},
		{"goroutine 17 [running]:\nmain.main()", 2, "goroutine 17 [running]:"},
		{quotedPanic, 3, "panic: runtime error: index out of range"},
		{"example.com/m: export data: gcimporter: bad type\n1 packages failed to load or type-check", 2, "example.com/m: export data: gcimporter: bad type"},
		{"example.com/m: export data: gcimporter: bad type", 3, ""},
		{"level=warning msg=\"[runner] the panic linter is unknown\"", 2, ""},
		{"level=error msg=\"Running error: unknown linters: 'panic: x'\"", 3, ""},
		{"", 2, ""},
		{"a.go: formatter panic: runtime error: slice bounds out of range", 2, "formatter panic: runtime error: slice bounds out of range"},
		{newer, 3, newer},
		{newer, 2, newer},
		{"", -1, "killed by a signal"},
		{"level=info msg=5\" tall " + quotedPanic, 3, "panic: runtime error: index out of range"},
	} {
		if got := Crash(Result{Exit: c.exit, Stderr: c.stderr}); got != c.want {
			t.Errorf("Crash(exit %d, %q) = %q, want %q", c.exit, c.stderr, got, c.want)
		}
	}
}

func TestReplayReportsAVxfmtCrash(t *testing.T) {
	dir := t.TempDir()
	stub := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	g := gate{
		vxlint: stub("vxlint", "exit 0\n"),
		vxfmt:  stub("vxfmt", "printf 'panic: runtime error: slice bounds out of range\\n\\ngoroutine 1 [running]:\\n' >&2\nexit 2\n"),
		shim:   stub("golangci-lint", "exit 0\n"),
		env:    os.Environ(),
	}
	s := &conformance.Scenario{Name: "gofmt/simplify", Files: []txtar.File{
		{Name: RecordedFile, Data: []byte("exit: 0\n")},
		{Name: BaseFile, Data: []byte("exit: 0\n")},
		{Name: BaseConfig, Data: []byte("version: \"2\"\n")},
		{Name: "go.mod", Data: []byte("module " + Module + "\n")},
		{Name: "a.go", Data: []byte("package m\n")},
	}}
	_, _, crash := g.replay(t, Linter{Name: "gofmt", Section: "formatters"}, s)
	if !strings.Contains(crash, "vxfmt: panic: runtime error: slice bounds out of range") {
		t.Errorf("replay returned crash %q for a vxfmt that panicked", crash)
	}
}
