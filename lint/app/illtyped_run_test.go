package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func illTypedModule(t *testing.T, extra map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.22\n",
		"ok/ok.go":    "package ok\n\nfunc Missing() {}\n",
		"gen/gen.go":  "package gen\n\nimport \"embed\"\n\n//go:embed dist\nvar FS embed.FS\n",
		"user/use.go": "package user\n\nimport \"example.com/m/gen\"\n\nvar _ = gen.FS\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	write(t, dir, files)
	return dir
}

func runIllTyped(t *testing.T, dir string) (code int, out, errOut string) {
	t.Helper()
	t.Chdir(dir)
	var o, e strings.Builder
	code = app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-typed", "govet", "./..."}, &o, &e)
	return code, o.String(), e.String()
}

func TestAnIllTypedPackageSilencesEveryOtherFindingInTheRun(t *testing.T) {
	code, out, errOut := runIllTyped(t, illTypedModule(t, nil))
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "gen/gen.go:5:12: pattern dist: no matching files found") {
		t.Errorf("no typecheck line:\n%s", out)
	}
	if strings.Contains(out, "Missing") {
		t.Errorf("a finding of a well-typed package survived:\n%s", out)
	}
	if strings.Contains(out, "could not import") {
		t.Errorf("the importer was reported before its failing dependency:\n%s", out)
	}
}

func TestAnImportWithoutGoFilesIsReportedAtTheImporter(t *testing.T) {
	code, out, errOut := runIllTyped(t, illTypedModule(t, map[string]string{"nogo/x.go": "//go:build ignore\n\npackage nogo\n", "nogo/use/use.go": "package use\n\nimport _ \"example.com/m/nogo\"\n"}))
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "nogo/use/use.go:3:10: could not import example.com/m/nogo (-: build constraints exclude all Go files in nogo)") {
		t.Errorf("importer line missing:\n%s", out)
	}
}

func TestAnImportThatFailsToCompileNestsItsCompilerOutput(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
		"ok/ok.go":     "package ok\n\nfunc Missing() {}\n",
		"cuse/cuse.go": "package cuse\n\nimport \"example.com/dep/cg\"\n\nfunc F(x string) { _ = x; var n int = cg.Level; _ = n }\n",
		"dep/go.mod":   "module example.com/dep\n\ngo 1.22\n",
		"dep/cg/cg.go": "package cg\n\n// #include \"vxc_missing_header.h\"\nimport \"C\"\n\nconst Level = 1\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if !strings.Contains(out, "cuse/cuse.go:3:8: could not import example.com/dep/cg (-: # example.com/dep/cg") || !strings.Contains(out, "vxc_missing_header.h") {
		t.Errorf("compiler output not nested:\n%s", out)
	}
	if strings.Contains(out, "invalid type") || strings.Contains(out, "Missing") {
		t.Errorf("a follow-on or unrelated finding leaked:\n%s", out)
	}
}

func TestOnlyOneBrokenPackageIsReportedWhenSeveralFailToTypeCheck(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"a/a.go": "package a\n\nvar _ = undefinedA\n",
		"b/b.go": "package b\n\nvar _ = undefinedB\n\nfunc Padding() int { return 1 }\n",
		"c/c.go": "package c\n\nvar _ = undefinedC\n\nfunc Padding() int { return 1 }\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s\n%s", code, out, errOut)
	}
	if n := strings.Count(out, "undefined: undefined"); n != 1 {
		t.Errorf("want one package reported, got %d:\n%s", n, out)
	}
}

func TestAMixedPackageNameDirectoryExitsSevenWithTheLoggedError(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":   "module example.com/m\n\ngo 1.22\n",
		"ok/ok.go": "package ok\n\nfunc Missing() {}\n",
		"mix/a.go": "package a\n",
		"mix/b.go": "package b\n",
	})
	code, out, errOut := runIllTyped(t, dir)
	if code != 7 {
		t.Fatalf("exit %d, want 7\n%s\n%s", code, out, errOut)
	}
	if out != "" {
		t.Errorf("stdout not empty:\n%s", out)
	}
	if !strings.Contains(errOut, "typechecking error: found packages a (a.go) and b (b.go) in ") {
		t.Errorf("no logged line:\n%s", errOut)
	}
}

func goListCalls(t *testing.T, dir string) []string {
	t.Helper()
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	logFile := filepath.Join(bin, "calls.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> " + logFile + "\nexec " + realGo + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	runIllTyped(t, dir)
	raw, _ := os.ReadFile(logFile)
	var calls []string
	for _, l := range strings.Split(string(raw), "\n") {
		if strings.Contains(l, "-json=Dir,ImportPath,ForTest") {
			calls = append(calls, l)
		}
	}
	return calls
}

func TestACleanTypedRunNeverCompilesThroughGoList(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "ok/ok.go": "package ok\n\nfunc F() int { return 1 }\n"})
	calls := goListCalls(t, dir)
	if len(calls) == 0 {
		t.Fatal("peer go list never ran")
	}
	for _, c := range calls {
		if strings.Contains(c, "-export") {
			t.Errorf("clean run compiled: %s", c)
		}
	}
}

func TestATypedRunWithALoadErrorListsAgainWithExport(t *testing.T) {
	calls := goListCalls(t, illTypedModule(t, nil))
	if len(calls) < 2 || strings.Contains(calls[0], "-export") || !strings.Contains(calls[len(calls)-1], "-export") {
		t.Errorf("want a plain listing then an -export one, got %q", calls)
	}
}
