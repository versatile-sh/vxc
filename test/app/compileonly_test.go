package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
)

type compileOnlyRow struct {
	name  string
	files map[string]string
	dirs  []string
	pkgs  []string
	flags []string
}

const (
	sourceError = "package e\n\nfunc E() int { return missing }\n"
	syntaxTest  = "package s\n\nimport \"testing\"\n\nfunc TestS(t *testing.T) { if 1 != 1 +* {} }\n"
	vetTest     = "package v\n\nimport (\n\t\"fmt\"\n\t\"testing\"\n)\n\nfunc TestV(t *testing.T) { fmt.Printf(\"%d\\n\", \"s\") }\n"
	plainTest   = "package e\n\nimport \"testing\"\n\nfunc TestE(t *testing.T) {}\n"
)

var runSummary = regexp.MustCompile(`(?m)^vxtest: [0-9.]+s wall, .*\n`)

var compileOnlyRows = []compileOnlyRow{
	{name: "one-package", pkgs: []string{"./a"}, flags: []string{"-c"}},
	{name: "file", pkgs: []string{"./a"}, flags: []string{"-c", "-o", "out/x.test"}},
	{name: "dir-slash", pkgs: []string{"./..."}, flags: []string{"-c", "-o", "out/"}},
	{name: "dir-existing", dirs: []string{"out"}, pkgs: []string{"./..."}, flags: []string{"-c", "-o=out"}},
	{name: "dev-null", pkgs: []string{"./..."}, flags: []string{"-c", "-o", os.DevNull}},
	{name: "several", pkgs: []string{"./..."}, flags: []string{"-c"}},
	{name: "several-file", pkgs: []string{"./..."}, flags: []string{"-c", "-o", "out/x.test"}},
	{name: "same-name", files: map[string]string{"x/util/util.go": "package util\n", "x/util/util_test.go": nameTest, "y/util/util.go": "package util\n", "y/util/util_test.go": nameTest}, pkgs: []string{"./x/util", "./y/util"}, flags: []string{"-c", "-o", "out/"}},
	{name: "no-test-files", files: map[string]string{"n/n.go": "package n\n"}, pkgs: []string{"./a", "./n"}, flags: []string{"-c", "-o", "out/"}},
	{name: "no-test-files-json", files: map[string]string{"n/n.go": "package n\n"}, pkgs: []string{"./n"}, flags: []string{"-c", "-json"}},
	{name: "compile-error", files: map[string]string{"e/e.go": sourceError, "e/e_test.go": plainTest}, pkgs: []string{"./a", "./e"}, flags: []string{"-c", "-o", "out/"}},
	{name: "compile-error-json", files: map[string]string{"e/e.go": sourceError, "e/e_test.go": plainTest}, pkgs: []string{"./a", "./e"}, flags: []string{"-c", "-json", "-o", "out/"}},
	{name: "setup-failure", files: map[string]string{"s/s.go": "package s\n", "s/s_test.go": syntaxTest}, pkgs: []string{"./a", "./s"}, flags: []string{"-c", "-o", "out/"}},
	{name: "vet-finding", files: map[string]string{"v/v.go": "package v\n", "v/v_test.go": vetTest}, pkgs: []string{"./v"}, flags: []string{"-c"}},
	{name: "build-flags", pkgs: []string{"./a"}, flags: []string{"-c", "-tags=x", "-trimpath", "-run=TestA", "-count=1", "-v"}},
}

func compileOnlyVx(t *testing.T, dir string, args ...string) (int, string, string, []string) {
	t.Helper()
	var out, errOut bytes.Buffer
	ctx, spawned := app.WatchGoTest(t.Context())
	code := app.Test(ctx, dir, args, &out, &errOut)
	return code, out.String(), errOut.String(), spawned()
}

func TestCompileOnlyMatchesGoTestWithoutSpawningIt(t *testing.T) {
	for _, row := range compileOnlyRows {
		t.Run(row.name, func(t *testing.T) {
			dir := repo(t)
			write(t, dir, row.files)
			for _, d := range row.dirs {
				if err := os.MkdirAll(filepath.Join(dir, d), 0o750); err != nil {
					t.Fatal(err)
				}
			}
			goCode, goOut, goErr := goTestFull(t, dir, slices.Concat(row.flags, row.pkgs)...)
			goFiles := written(t, dir)
			code, out, errOut, spawned := compileOnlyVx(t, dir, slices.Concat([]string{"-build", "native"}, row.pkgs, []string{"--"}, row.flags)...)
			files := written(t, dir)
			if len(spawned) > 0 {
				t.Fatalf("vxtest spawned go test: %q", spawned)
			}
			norm := func(s string) []string { return strings.Split(s, "\n") }
			if slices.Contains(row.flags, "-json") {
				norm = normalizeJSON
			}
			errOut = runSummary.ReplaceAllString(errOut, "")
			if code != goCode || !slices.Equal(norm(out), norm(goOut)) || errOut != goErr || !slices.Equal(files, goFiles) {
				t.Fatalf("exit go %d vxtest %d\nfiles go %q vxtest %q\nstdout go:\n%s\nvxtest:\n%s\nstderr go:\n%s\nvxtest:\n%s", goCode, code, goFiles, files, goOut, out, goErr, errOut)
			}
		})
	}
}

func TestCompileOnlyFallsBackOnlyForAFlagItDoesNotBuild(t *testing.T) {
	dir := repo(t)
	_, _, _, spawned := compileOnlyVx(t, dir, "./a", "--", "-c", "-coverprofile=c.out")
	written(t, dir)
	if !slices.Equal(spawned, []string{"-c with a flag or a package set the native compile-only build does not handle"}) {
		t.Fatalf("spawned %q", spawned)
	}
}

func TestCompileOnlyKeepsDebugInformation(t *testing.T) {
	dir := repo(t)
	code, _, errOut, spawned := compileOnlyVx(t, dir, "./a", "--", "-c", "-o", "out/a.test")
	if code != 0 || len(spawned) > 0 {
		t.Fatalf("code %d spawned %q err %q", code, spawned, errOut)
	}
	b, err := os.ReadFile(filepath.Join(dir, "out", "a.test"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(".debug_info")) && !bytes.Contains(b, []byte(".zdebug_info")) {
		t.Fatal("the compile-only binary has no DWARF section")
	}
}
