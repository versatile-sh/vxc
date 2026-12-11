package app_test

import (
	"encoding/json"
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
		for _, want := range []string{
			"cmd/bad/b.go:5:12: pattern missing.txt: no matching files found",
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

func TestAPackageWithoutTestFilesThatDoesNotCompileFailsTheRunAsGoTestDoes(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":        "module example.com/p\n\ngo 1.22\n",
		"ok/ok.go":      "package ok\n",
		"ok/ok_test.go": "package ok\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n",
		"dep/d.go":      "package dep\n\nfunc F() int { return undefinedThing }\n",
		"gen/main.go":   "package main\n\nimport \"example.com/p/dep\"\n\nfunc main() { _ = dep.F() }\n",
		"none/n.go":     "package none\n",
	})
	cache := t.TempDir()
	for range 2 {
		code, out, errOut := run(t, dir, "-all", "-cache", cache, "./...", "--", "-count=1")
		for _, want := range []string{
			"dep/d.go:3:23: undefined: undefinedThing",
			"FAIL\texample.com/p/dep [build failed]",
			"FAIL\texample.com/p/gen [build failed]",
			"?   \texample.com/p/none\t[no test files]",
			"ok  \texample.com/p/ok\t",
		} {
			if !strings.Contains(out, want) {
				t.Fatalf("go test prints %q: code %d out %q err %q", want, code, out, errOut)
			}
		}
		if code != 1 || slices.Count(strings.Split(out, "\n"), "FAIL") != 1 {
			t.Fatalf("go test exits 1 and prints one FAIL line for a package that does not build: code %d out %q", code, out)
		}
	}
}
