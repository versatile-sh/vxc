package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestExitWithoutTrailingNewlineEndsTheLineBeforeFail(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"p/p.go":      "package p\n",
		"p/p_test.go": "package p\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestP(t *testing.T) {\n\tfmt.Print(\"partial\")\n\tos.Exit(3)\n}\n",
	})
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir())
	if code != 1 || !strings.Contains(out, "partial\nFAIL\texample.com/p/p\t") {
		t.Fatalf("the partial line must end before the FAIL line, as under go test: code %d out %q err %q", code, out, errOut)
	}
}

func TestAPackageThatFailsToBuildFallsBackToGoTestWhileTheOthersStream(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"b/b.go":      "package b\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { undefined() }\n",
		"c/c.go":      "package c\n",
		"c/c_test.go": "package c\n\nimport \"testing\"\n\nfunc TestC(t *testing.T) {}\n",
	})
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "./...", "--", "-json")
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if !json.Valid([]byte(line)) {
			t.Fatalf("a line of the -json stream is not one whole event: %q\nout %q err %q", line, out, errOut)
		}
	}
	a, b, c := strings.Index(out, `"Package":"example.com/p/a","Elapsed`), strings.Index(out, `"Action":"fail","Package":"example.com/p/b"`), strings.Index(out, `"Package":"example.com/p/c","Elapsed`)
	if code != 1 || a < 0 || b < a || c < b {
		t.Fatalf("want a passing, b failing to build and c passing, in package order: code %d out %q err %q", code, out, errOut)
	}
}

func TestAPackageWithoutTestFilesIsAStartOutputAndSkipEventUnderJSON(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"b/b.go":      "package b\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
	})
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "./...", "--", "-json")
	var actions []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var e struct{ Action, Package, Output string }
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("a line of the -json stream is not an event: %q\nout %q err %q", line, out, errOut)
		}
		if e.Package == "example.com/p/a" {
			actions = append(actions, e.Action+" "+e.Output)
		}
	}
	want := []string{"start ", "output ?   \texample.com/p/a\t[no test files]\n", "skip "}
	if code != 0 || !slices.Equal(actions, want) || !strings.Contains(out, `"Action":"skip","Package":"example.com/p/a","Elapsed":0}`) {
		t.Fatalf("want go test -json's events for a package without test files: %q, got %q (code %d)", want, actions, code)
	}
}

func TestAPackageWithoutTestFilesThatCannotBeLoadedFailsTheRunAsGoTestDoes(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":        "module example.com/p\n\ngo 1.22\n",
		"ok/ok.go":      "package ok\n",
		"ok/ok_test.go": "package ok\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n",
		"cmd/bad/b.go":  "package bad\n\nimport _ \"embed\"\n\n//go:embed missing.txt\nvar s string\n",
		"cmd/dep/d.go":  "package dep\n\nimport _ \"example.com/p/cmd/bad\"\n",
	})
	cache := t.TempDir()
	for range 2 {
		code, out, errOut := run(t, dir, "-all", "-cache", cache, "./...", "--", "-count=1")
		if want := "cmd/bad/b.go:5:12: pattern missing.txt: no matching files found"; !strings.Contains(errOut, want) {
			t.Fatalf("go test prints %q on stderr: code %d out %q err %q", want, code, out, errOut)
		}
		for _, want := range []string{
			"FAIL\texample.com/p/cmd/bad [setup failed]",
			"FAIL\texample.com/p/cmd/dep [setup failed]",
			"ok  \texample.com/p/ok\t",
		} {
			if !strings.Contains(out, want) {
				t.Fatalf("go test prints %q: code %d out %q err %q", want, code, out, errOut)
			}
		}
		if code != 1 || strings.Contains(out, "[no test files]") {
			t.Fatalf("go test exits 1 and never calls them test-less: code %d out %q", code, out)
		}
	}
	code, out, errOut := run(t, dir, "-all", "-cache", cache, "./...", "--", "-json")
	actions := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var e struct{ Action, Package, ImportPath string }
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("bad event %q: %v", line, err)
		}
		actions[e.Action+" "+e.Package+e.ImportPath] = line
	}
	for _, want := range []string{"build-fail example.com/p/cmd/bad", "fail example.com/p/cmd/bad", "fail example.com/p/cmd/dep"} {
		if _, ok := actions[want]; !ok {
			t.Fatalf("-json lacks %q: code %d out %q err %q", want, code, out, errOut)
		}
	}
	if code != 1 || strings.Contains(out, "no test files") {
		t.Fatalf("-json exits 1: code %d out %q", code, out)
	}
}

var brokenModule = map[string]string{
	"go.mod":          "module example.com/p\n\ngo 1.22\n",
	"a/dep/d.go":      "package dep\n\nfunc F() int { return undefinedThing }\n",
	"b/ok/ok.go":      "package ok\n",
	"b/ok/ok_test.go": "package ok\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n",
	"c/emb/e.go":      "package emb\n\nimport _ \"embed\"\n\n//go:embed missing.txt\nvar s string\n",
	"d/gen/main.go":   "package main\n\nimport \"example.com/p/a/dep\"\n\nfunc main() { _ = dep.F() }\n",
	"e/none/n.go":     "package none\n",
}

func TestAPackageWithoutTestFilesThatDoesNotCompileFailsTheRunAsGoTestDoes(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, brokenModule)
	cache := t.TempDir()
	for range 2 {
		code, out, errOut := run(t, dir, "-all", "-cache", cache, "./...", "--", "-count=1")
		for _, c := range []struct {
			stream, text string
			want         []string
		}{
			{"stdout", out, []string{"FAIL\texample.com/p/c/emb [setup failed]", "FAIL\texample.com/p/a/dep [build failed]", "ok  \texample.com/p/b/ok\t",
				"FAIL\texample.com/p/d/gen [build failed]", "?   \texample.com/p/e/none\t[no test files]"}},
			{"stderr", errOut, []string{"c/emb/e.go:5:12: pattern missing.txt: no matching files found", "dep/d.go:3:23: undefined: undefinedThing"}},
		} {
			at := -1
			for _, w := range c.want {
				i := strings.Index(c.text, w)
				if i < at || i < 0 {
					t.Fatalf("go test prints %q on %s after the previous line: load failures first, then import path order: code %d out %q err %q", w, c.stream, code, out, errOut)
				}
				at = i
			}
		}
		if code != 1 || strings.Count("\n"+out, "\nFAIL\n") != 1 || !strings.HasSuffix(out, "FAIL\n") {
			t.Fatalf("go test exits 1 and ends with one FAIL line: code %d out %q", code, out)
		}
	}
}

func TestAnImportCycleFailsItsPackagesAndRunsTheOthers(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n\nimport _ \"example.com/p/b\"\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"b/b.go":      "package b\n\nimport _ \"example.com/p/a\"\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
		"c/c_test.go": "package c\n\nimport \"testing\"\n\nfunc TestC(t *testing.T) {}\n",
	})
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "./...")
	for _, want := range []string{"FAIL\texample.com/p/a [setup failed]", "FAIL\texample.com/p/b [setup failed]", "ok  \texample.com/p/c\t"} {
		if code != 1 || !strings.Contains(out, want) {
			t.Fatalf("an import cycle: code %d, want 1 and %q: out %q err %q", code, want, out, errOut)
		}
	}
}

func TestBuildFailuresOfPackagesWithoutTestFilesAreInTheJSONEventsAndTheAgentOutput(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, brokenModule)
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "./...", "--", "-json")
	got := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var e struct{ Action, Package, ImportPath, Test string }
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("bad event %q: %v", line, err)
		}
		got[e.Action+" "+e.Package+e.ImportPath] = true
	}
	for _, want := range []string{"build-fail example.com/p/a/dep", "fail example.com/p/a/dep", "fail example.com/p/d/gen", "build-fail example.com/p/c/emb", "skip example.com/p/e/none", "pass example.com/p/b/ok"} {
		if !got[want] {
			t.Fatalf("-json lacks %q: code %d out %q err %q", want, code, out, errOut)
		}
	}
	if code != 1 {
		t.Fatalf("-json exits 1: code %d", code)
	}
	code, out, errOut = run(t, dir, "-all", "-cache", t.TempDir(), "./...", "-format", "agent")
	for _, want := range []string{"BUILD example.com/p/a/dep", "at a/dep/d.go:3", "FAIL example.com/p/d/gen", `"exit":1`} {
		if !strings.Contains(out, want) {
			t.Fatalf("agent output lacks %q: code %d out %q err %q", want, code, out, errOut)
		}
	}
	if code != 1 {
		t.Fatalf("agent exits 1: code %d", code)
	}
}

func TestSinceKeepsTheBareBuildCheckToTheSelectedPackages(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, brokenModule)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	write(t, dir, map[string]string{"b/ok/ok.go": "package ok\n\nconst X = 1\n"})
	code, out, errOut := run(t, dir, "-since", "HEAD", "-cache", t.TempDir(), "./...", "--", "-count=1")
	if code != 0 || strings.Contains(out, "dep") || strings.Contains(out, "none") || !strings.Contains(out, "ok  \texample.com/p/b/ok\t") {
		t.Fatalf("a change to an unrelated package selects only it: code %d out %q err %q", code, out, errOut)
	}
	write(t, dir, map[string]string{"a/dep/d.go": "package dep\n\nfunc F() int { return undefinedThing }\n\nconst X = 1\n"})
	code, out, _ = run(t, dir, "-since", "HEAD", "-cache", t.TempDir(), "./...", "--", "-count=1")
	if code != 1 || !strings.Contains(out, "FAIL\texample.com/p/a/dep [build failed]") || !strings.Contains(out, "FAIL\texample.com/p/d/gen [build failed]") {
		t.Fatalf("a change to the broken package fails it and its dependents: code %d out %q", code, out)
	}
}

func TestPackagesWithoutTestFilesAreCheckedWithoutRunningGoTest(t *testing.T) {
	env(t)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin, logFile := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	shim := "#!/bin/sh\necho \"$@\" >> '" + logFile + "'\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(shim), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := t.TempDir()
	write(t, dir, brokenModule)
	code, out, errOut := run(t, dir, "-all", "-cache", t.TempDir(), "./...", "--", "-count=1")
	calls, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range strings.Split(strings.TrimSpace(string(calls)), "\n") {
		if strings.HasPrefix(call, "test ") && !strings.Contains(call, " -c ") {
			t.Fatalf("vxtest never runs go test, only compile and link: %q", call)
		}
	}
	if code != 1 || !strings.Contains(out, "FAIL\texample.com/p/a/dep [build failed]") || !strings.Contains(out, "?   \texample.com/p/e/none\t[no test files]") {
		t.Fatalf("the build failures and the test-less package are reported natively: code %d out %q err %q", code, out, errOut)
	}
}
