package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAScheduledBuildChecksPackagesWithoutTestFilesItself(t *testing.T) {
	files := map[string]string{
		"go.mod":       "module example.com/p\n\ngo 1.22\n",
		"a/a.go":       "package a\n",
		"a/a_test.go":  "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"lib/l.go":     "package lib\n\nimport \"embed\"\n\n//go:embed l.txt\nvar L embed.FS\n",
		"lib/l.txt":    "text\n",
		"cmd/main.go":  "package main\n\nimport _ \"example.com/p/lib\"\n\nfunc main() {}\n",
		"tool/main.go": "package main\n\nfunc main() {}\n",
	}
	cases := []struct {
		name, file, body string
		flags            []string
		byGo             string
	}{
		{name: "every package"},
		{name: "without vet", flags: []string{"-vet=off"}},
		{name: "no test selected", flags: []string{"-run=^$"}},
		{name: "a broken package goes to go alone", file: "tool/main.go", body: "package main\n\nfunc main() { undefined() }\n", byGo: "example.com/p/tool"},
		{name: "cgo goes to go alone", file: "withc/c.go", body: "package withc\n\nimport \"C\"\n", byGo: "example.com/p/withc"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := coverRepo(t, files)
			t.Setenv("CGO_ENABLED", "1")
			freshVxtestCaches(t)
			if c.file != "" {
				write(t, dir, map[string]string{c.file: c.body})
			}
			wantCode, want := goTest(t, dir, append(c.flags, "./...")...)
			calls := goCalls(t)
			code, out, errOut := run(t, dir, append([]string{"-all", "-no-tui", "-vet-engine", "go", "-build", "scheduled", "-cache", t.TempDir(), "./...", "--"}, c.flags...)...)
			if code != wantCode || strings.Join(verdictLines(t, out+errOut, false), "\n") != strings.Join(verdictLines(t, want, false), "\n") {
				t.Fatalf("exit %d, go test exits %d\nvxtest:\n%s%s\ngo test:\n%s", code, wantCode, out, errOut, want)
			}
			var compiled []string
			for line := range strings.Lines(calls()) {
				if strings.HasPrefix(line, "test ") || strings.HasPrefix(line, "build ") || strings.Contains(line, " -export ") && strings.Contains(line, "example.com/p") {
					compiled = append(compiled, strings.TrimSpace(line))
				}
			}
			if c.byGo == "" && len(compiled) > 0 || c.byGo != "" && (len(compiled) != 1 || !strings.HasPrefix(compiled[0], "test -c -json ") || !strings.HasSuffix(compiled[0], " "+c.byGo)) {
				t.Errorf("go compiled %q, want only %q", compiled, c.byGo)
			}
		})
	}
}

func TestAnEditOfAPackageWithoutTestFilesAloneFindsTheObjectsOfTheRunBefore(t *testing.T) {
	files := map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"bare/b.go":   "package bare\n",
	}
	dir := coverRepo(t, files)
	freshVxtestCaches(t)
	cache := t.TempDir()
	t.Setenv("VXTEST_OBJECT_CACHE", "")
	args := []string{"-all", "-no-tui", "-vet-engine", "go", "-build", "scheduled", "-cache", cache, "./..."}
	for _, body := range []string{"", "var B = 1\n"} {
		write(t, dir, map[string]string{"bare/b.go": "package bare\n\n" + body})
		if code, out, errOut := run(t, dir, args...); code != 0 {
			t.Fatalf("exit %d\n%s%s", code, out, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(cache, "obj")); err == nil {
		t.Error("a run without a tested package to build keeps its objects in another place than every other run")
	}
}
