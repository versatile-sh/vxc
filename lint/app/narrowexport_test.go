package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

const (
	narrowLeaf = "package l0\n\nconst L = 0\n"
	narrowLow  = "package low\n\nimport \"example.com/m/l0\"\n\nvar V int = \"low\" + l0.L\n"
	narrowHigh = "package high\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/m/low\"\n)\n\nvar W string = http.StatusOK + low.V\n"
	narrowSafe = "package safe\n\nimport \"net/http\"\n\nvar S = http.StatusOK\n"
)

func recordedCalls(t *testing.T, failOn string) (calls func() []string) {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "calls.log")
	script := "#!/bin/sh\necho \"$*\" >> " + log + "\n"
	if failOn != "" {
		script += "case \"$*\" in *-export*" + failOn + "*) ;; *-export*) exit 1 ;; esac\n"
	}
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script+"exec "+real+" \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		raw, _ := os.ReadFile(log)
		return strings.Split(strings.TrimSpace(string(raw)), "\n")
	}
}

func recordedGo(t *testing.T, failOn string) (exports func() []string) {
	t.Helper()
	calls := recordedCalls(t, failOn)
	return func() []string {
		return slices.DeleteFunc(calls(), func(l string) bool { return !strings.Contains(l, "-export") })
	}
}

func narrowModule(t *testing.T, files map[string]string) (patterns []string) {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/m\n\ngo 1.22\n"
	write(t, dir, files)
	t.Chdir(dir)
	return []string{filepath.Join(dir, "...")}
}

func narrowedLikeWhole(t *testing.T, patterns, broken []string) {
	t.Helper()
	got, gotLog, err := app.PeerTypecheck(patterns, nil, broken, true)
	if err != nil {
		t.Fatal(err)
	}
	want, wantLog, err := app.WholeTypecheck(patterns, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(want)+len(wantLog) == 0 || !slices.Equal(got, want) || !slices.Equal(gotLog, wantLog) {
		t.Errorf("narrowed typecheck:\n%v %v\nwhole export:\n%v %v", got, gotLog, want, wantLog)
	}
}

func wholeExports(exports []string) int {
	n := 0
	for _, l := range exports {
		if strings.Contains(l, "...") {
			n++
		}
	}
	return n
}

func TestABrokenLowPackageIsExportedWithoutThePackagesAboveIt(t *testing.T) {
	patterns := narrowModule(t, map[string]string{"l0/l.go": narrowLeaf, "low/low.go": narrowLow, "high/high.go": narrowHigh, "safe/safe.go": narrowSafe})
	exports := recordedGo(t, "")
	narrowedLikeWhole(t, patterns, []string{"example.com/m/low"})
	ran := exports()
	if len(ran) != 2 || wholeExports(ran) != 1 || strings.Contains(ran[0], "high") || strings.Contains(ran[0], "safe") || !strings.Contains(ran[0], "low") {
		t.Errorf("want one export of the low packages, then the whole export of the reference; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestAHintThatNamesAHealthyPackageFallsBackToTheWholeExport(t *testing.T) {
	patterns := narrowModule(t, map[string]string{"l0/l.go": narrowLeaf, "low/low.go": narrowLow, "safe/safe.go": narrowSafe})
	exports := recordedGo(t, "")
	narrowedLikeWhole(t, patterns, []string{"example.com/m/l0"})
	if ran := exports(); len(ran) != 3 || wholeExports(ran) != 2 || strings.Contains(ran[0], "...") {
		t.Errorf("want a narrowed export, the whole export and the reference; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestAHintThatMatchesNoPackageRunsTheWholeExportOnly(t *testing.T) {
	patterns := narrowModule(t, map[string]string{"l0/l.go": narrowLeaf, "low/low.go": narrowLow, "safe/safe.go": narrowSafe})
	exports := recordedGo(t, "")
	narrowedLikeWhole(t, patterns, []string{"example.com/elsewhere"})
	if ran := exports(); len(ran) != 2 || wholeExports(ran) != 2 {
		t.Errorf("want only whole exports; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestARunWithoutAKnownFailureListsOnce(t *testing.T) {
	patterns := narrowModule(t, map[string]string{"l0/l.go": narrowLeaf, "safe/safe.go": narrowSafe})
	calls := recordedCalls(t, "")
	if issues, logged, err := app.PeerTypecheck(patterns, nil, nil, false); err != nil || len(issues)+len(logged) != 0 {
		t.Fatalf("a clean module: %v %v %v", issues, logged, err)
	}
	if ran := calls(); len(ran) != 1 || !strings.Contains(ran[0], "-export") || !strings.Contains(ran[0], "...") {
		t.Errorf("want the whole export and no other go command; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestABrokenTopPackageRunsTheWholeExportOnly(t *testing.T) {
	patterns := narrowModule(t, map[string]string{"l0/l.go": narrowLeaf, "top/top.go": "package top\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/m/l0\"\n)\n\nvar V string = http.StatusOK + l0.L\n"})
	exports := recordedGo(t, "")
	narrowedLikeWhole(t, patterns, []string{"example.com/m/top"})
	if ran := exports(); len(ran) != 2 || wholeExports(ran) != 2 {
		t.Errorf("want only whole exports; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestAnImportCycleRunsTheWholeExportOnly(t *testing.T) {
	patterns := narrowModule(t, map[string]string{
		"l0/l.go": narrowLeaf, "low/low.go": narrowLow, "safe/safe.go": narrowSafe,
		"ca/a.go": "package ca\n\nimport \"example.com/m/cb\"\n\nconst A = cb.B\n",
		"cb/b.go": "package cb\n\nimport \"example.com/m/ca\"\n\nconst B = ca.A\n",
	})
	exports := recordedGo(t, "")
	narrowedLikeWhole(t, patterns, []string{"example.com/m/low"})
	if ran := exports(); len(ran) != 2 || wholeExports(ran) != 2 {
		t.Errorf("want only whole exports; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestALoadErrorWithoutAPositionRunsTheWholeExportOnly(t *testing.T) {
	patterns := narrowModule(t, map[string]string{
		"l0/l.go": narrowLeaf, "low/low.go": narrowLow, "safe/safe.go": narrowSafe,
		"mixed/a.go": "package a\n", "mixed/b.go": "package b\n",
	})
	exports := recordedGo(t, "")
	narrowedLikeWhole(t, patterns, []string{"example.com/m/low"})
	if ran := exports(); len(ran) != 2 || wholeExports(ran) != 2 {
		t.Errorf("want only whole exports; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestACgoPackageThatFailsAboveItsListedHeightWidensTheExport(t *testing.T) {
	patterns := narrowModule(t, map[string]string{
		"cg/cg.go":     "package cg\n\n// #include \"vxc_missing_header.h\"\nimport \"C\"\n\nconst Level = 1\n",
		"mid/mid.go":   "package mid\n\nimport \"errors\"\n\nvar ErrMid = errors.New(\"mid\")\n",
		"safe/safe.go": narrowSafe,
	})
	exports := recordedGo(t, "")
	narrowedLikeWhole(t, patterns, []string{"example.com/m/cg"})
	ran := exports()
	if len(ran) != 3 || wholeExports(ran) != 1 || strings.Contains(ran[0], "mid") || !strings.Contains(ran[1], "mid") || strings.Contains(ran[1], "safe") {
		t.Errorf("want the cgo package, then it with the packages up to its export height, then the reference; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestALoadErrorPlacedByAnotherImporterFallsBackToTheWholeExport(t *testing.T) {
	patterns := narrowModule(t, map[string]string{
		"a/a.go": "package a\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/m/nope\"\n)\n\nvar V = http.StatusOK + nope.X\n",
		"z/z.go": "package z\n\nimport \"example.com/m/nope\"\n\nvar V = nope.X\n",
	})
	exports := recordedGo(t, "")
	narrowedLikeWhole(t, patterns, nil)
	if ran := exports(); len(ran) != 3 || wholeExports(ran) != 2 || strings.Contains(ran[0], "...") {
		t.Errorf("want a narrowed export, the whole export and the reference; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestANarrowedExportThatFailsFallsBackToTheWholeExport(t *testing.T) {
	patterns := narrowModule(t, map[string]string{"l0/l.go": narrowLeaf, "low/low.go": narrowLow, "safe/safe.go": narrowSafe})
	exports := recordedGo(t, "...")
	narrowedLikeWhole(t, patterns, []string{"example.com/m/low"})
	if ran := exports(); len(ran) != 3 || wholeExports(ran) != 2 || strings.Contains(ran[0], "...") {
		t.Errorf("want a failed narrowed export, the whole export and the reference; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestAFailingCgoPackageNeverStartsAWholeModuleExport(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":       "module example.com/m\n\ngo 1.22\n",
		"cg/cg.go":     "package cg\n\n// #include \"vxc_missing_header.h\"\nimport \"C\"\n\nconst Level = 1\n",
		"use/use.go":   "package use\n\nimport \"example.com/m/cg\"\n\nfunc F() int { return cg.Level }\n",
		"safe/safe.go": narrowSafe,
	})
	exports := recordedGo(t, "")
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 || !strings.HasPrefix(out, "cg/cg.go:1: : # example.com/m/cg\n") || !strings.Contains(out, "vxc_missing_header.h") {
		t.Fatalf("exit %d\n%s\n%s", code, out, errOut)
	}
	if ran := exports(); len(ran) == 0 || wholeExports(ran) != 0 || slices.ContainsFunc(ran, func(l string) bool { return strings.Contains(l, "safe") }) {
		t.Errorf("want only exports of the packages at or below the failing one; ran:\n%s", strings.Join(ran, "\n"))
	}
}

func TestATypeErrorBelowAnotherIsExportedWithoutThePackageAboveIt(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "l0/l.go": narrowLeaf, "low/low.go": narrowLow, "high/high.go": narrowHigh, "safe/safe.go": narrowSafe})
	exports := recordedGo(t, "")
	code, out, errOut := runIllTyped(t, dir)
	if code != 1 || !strings.HasPrefix(out, "low/low.go:1: : # example.com/m/low\nlow/low.go:5:13: ") || strings.Contains(out, "high") {
		t.Fatalf("exit %d\n%s\n%s", code, out, errOut)
	}
	ran := exports()
	peer := slices.DeleteFunc(slices.Clone(ran), func(call string) bool {
		args := strings.Fields(call)
		return len(args) >= 5 && slices.Contains(args, "-compiled") &&
			slices.Contains(args, "-json=ImportPath,Dir,CompiledGoFiles,Error") &&
			!slices.Contains(args, "-deps") && !strings.Contains(call, dir)
	})
	if len(peer) != 1 || wholeExports(ran) != 0 || !strings.Contains(peer[0], filepath.Join(dir, "low")) ||
		slices.ContainsFunc(ran, func(call string) bool {
			return strings.Contains(call, filepath.Join(dir, "high")) || strings.Contains(call, filepath.Join(dir, "safe"))
		}) {
		t.Errorf("want one peer export of the low package; ran:\n%s", strings.Join(ran, "\n"))
	}
}
