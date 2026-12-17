package app_test

import (
	"encoding/json"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var packagesWithoutTests = map[string]string{
	"go.mod":         "module example.com/p\n\ngo 1.22\n",
	"a/a.go":         "package a\n\nfunc A() int { return 1 }\n",
	"a/a_test.go":    "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
	"clean/c.go":     "package clean\n",
	"cmd/main.go":    "package main\n\nfunc main() {}\n",
	"nomain/n.go":    "package main\n\nvar N = 1\n",
	"excl/e.go":      "package excl\n",
	"excl/e_test.go": "//go:build never\n\npackage excl\n\nimport \"testing\"\n\nfunc TestE(t *testing.T) {}\n",
	"gone/g_test.go": "//go:build never\n\npackage gone\n",
	"print/p.go":     "package print\n\nimport \"fmt\"\n\nfunc P() { fmt.Printf(\"%d\\n\", \"x\") }\n",
	"calls/c.go":     "package calls\n\nimport \"example.com/p/print\"\n\nfunc C() { print.P() }\n",
	"twice/t.go":     "package twice\n\nfunc T(a, b bool) bool { return a || b || a }\n",
	"withc/c.go":     "package withc\n\n// int one(void) { return 1; }\nimport \"C\"\n\nimport \"fmt\"\n\nfunc C1() { fmt.Printf(\"%s\\n\", int(C.one())) }\n",
}

func brokenPackagesWithoutTests() map[string]string {
	files := maps.Clone(packagesWithoutTests)
	files["dep/d.go"] = "package dep\n\nfunc D() int { return \"x\" }\n"
	files["uses/u.go"] = "package uses\n\nimport \"example.com/p/dep\"\n\nvar U = dep.D()\n"
	return files
}

var testTimes = regexp.MustCompile(`\t(\d+\.\d+s|\(cached\))`)

func verdictLines(t *testing.T, out string, asJSON bool) []string {
	t.Helper()
	var got []string
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(withoutTestTimes(testTimes.ReplaceAllString(line, "\tT")))
		if line == "" || strings.HasPrefix(line, "vxtest: ") {
			continue
		}
		if asJSON {
			e := map[string]any{}
			if err := json.Unmarshal([]byte(line), &e); err != nil {
				t.Fatalf("%q is not an event: %v", line, err)
			}
			if e["Package"] == "example.com/p/a" {
				continue
			}
			delete(e, "Time")
			delete(e, "Elapsed")
			raw, err := json.Marshal(e)
			if err != nil {
				t.Fatal(err)
			}
			line = string(raw)
		}
		got = append(got, line)
	}
	slices.Sort(got)
	return got
}

func TestPackagesWithoutTestFilesGetTheVerdictOfGoTest(t *testing.T) {
	for name, files := range map[string]map[string]string{"vet findings": packagesWithoutTests, "compile errors": brokenPackagesWithoutTests()} {
		for _, flags := range [][]string{nil, {"-vet=off"}, {"-vet=bool"}, {"-vet=bool,printf"}, {"-json"}} {
			t.Run(name+" "+strings.Join(flags, " "), func(t *testing.T) {
				dir := coverRepo(t, files)
				t.Setenv("CGO_ENABLED", "1")
				wantCode, out := goTest(t, dir, append(slices.Clone(flags), "./...")...)
				asJSON := slices.Contains(flags, "-json")
				want := verdictLines(t, out, asJSON)
				if (wantCode == 0) != (name == "vet findings" && slices.Contains(flags, "-vet=off")) {
					t.Fatalf("go test exits %d, so the case proves nothing:\n%s", wantCode, out)
				}
				for _, mode := range []string{"go", "native", "scheduled"} {
					freshVxtestCaches(t)
					cache := t.TempDir()
					for _, round := range []string{"first", "repeated"} {
						code, stdout, stderr := run(t, dir, append([]string{"-all", "-no-tui", "-build", mode, "-cache", cache, "./...", "--"}, flags...)...)
						if got := verdictLines(t, stdout+stderr, asJSON); code != wantCode || !slices.Equal(got, want) {
							t.Errorf("-build %s, %s run: exit %d, go test exits %d\nvxtest:\n%s\ngo test:\n%s", mode, round, code, wantCode, strings.Join(got, "\n"), strings.Join(want, "\n"))
						}
					}
				}
			})
		}
	}
}

func TestPackagesWithoutTestFilesUnderTheVxlintVetEngineGetTheVerdictOfGoTest(t *testing.T) {
	exe, err := vxlintBinary()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VXTEST_VXLINT", exe)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	for name, files := range map[string]map[string]string{"vet findings": packagesWithoutTests, "compile errors": brokenPackagesWithoutTests()} {
		for _, flags := range [][]string{nil, {"-vet=off"}, {"-vet=bools"}, {"-json"}} {
			t.Run(name+" "+strings.Join(flags, " "), func(t *testing.T) {
				dir := coverRepo(t, files)
				t.Setenv("CGO_ENABLED", "1")
				wantCode, out := goTest(t, dir, append(slices.Clone(flags), "./...")...)
				asJSON := slices.Contains(flags, "-json")
				want := verdictLines(t, out, asJSON)
				for _, mode := range []string{"go", "native"} {
					freshVxtestCaches(t)
					calls := goCallLog(t)
					code, stdout, stderr := run(t, dir, append([]string{"-all", "-no-tui", "-build", mode, "-vet-engine", "vxlint", "-cache", t.TempDir(), "./...", "--"}, flags...)...)
					if got := verdictLines(t, stdout+stderr, asJSON); code != wantCode || !slices.Equal(got, want) {
						t.Errorf("-build %s: exit %d, go test exits %d\nvxtest:\n%s\ngo test:\n%s", mode, code, wantCode, strings.Join(got, "\n"), strings.Join(want, "\n"))
					}
					log, err := os.ReadFile(calls)
					if err != nil {
						t.Fatal(err)
					}
					for line := range strings.Lines(string(log)) {
						if name == "vet findings" && strings.HasPrefix(line, "test -c -json") && !strings.Contains(line, "-vet=off") && strings.Contains(line, "example.com/p/clean") {
							t.Errorf("-build %s: go vetted a package vxlint had found clean: %s", mode, line)
						}
					}
				}
			})
		}
	}
}
