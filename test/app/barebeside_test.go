package app_test

import (
	"strings"
	"testing"
)

func TestPackagesWithAndWithoutTestFilesShareOneGoCommand(t *testing.T) {
	files := map[string]string{
		"go.mod":      "module example.com/p\n\ngo 1.22\n",
		"a/a.go":      "package a\n\nimport _ \"example.com/p/lib\"\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"lib/l.go":    "package lib\n",
		"cmd/main.go": "package main\n\nfunc main() {}\n",
	}
	for _, c := range []struct {
		name, file, body string
		flags            []string
		commands         int
	}{
		{name: "all sound", commands: 1},
		{name: "two packages of one name", file: "deep/cmd/c.go", body: "package cmd\n", commands: 2},
		{name: "the name of a tested package", file: "deep/a/a.go", body: "package a\n", commands: 2},
		{name: "without vet", flags: []string{"-vet=off"}, commands: 1},
		{name: "a main package that does not compile", file: "cmd/main.go", body: "package main\n\nfunc main() { undefined() }\n", commands: 2},
		{name: "a finding of vet", file: "lib/l.go", body: "package lib\n\nimport \"fmt\"\n\nfunc L() { fmt.Printf(\"%d\", \"x\") }\n", commands: 2},
		{name: "a test that does not compile", file: "a/a_test.go", body: "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { undefined() }\n", commands: 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := coverRepo(t, files)
			freshVxtestCaches(t)
			if c.file != "" {
				write(t, dir, map[string]string{c.file: c.body})
			}
			wantCode, want := goTest(t, dir, append(c.flags, "./...")...)
			calls := goCalls(t)
			args := append([]string{"-all", "-no-tui", "-vet-engine", "go", "-build", "go", "-cache", t.TempDir(), "./...", "--"}, c.flags...)
			code, out, errOut := run(t, dir, args...)
			if code != wantCode || strings.Join(verdictLines(t, out+errOut, false), "\n") != strings.Join(verdictLines(t, want, false), "\n") {
				t.Fatalf("exit %d, go test exits %d\nvxtest:\n%s%s\ngo test:\n%s", code, wantCode, out, errOut, want)
			}
			made := 0
			for line := range strings.Lines(calls()) {
				if strings.HasPrefix(line, "test -c ") {
					made++
				}
			}
			if wantCode == 0 && made != c.commands || wantCode != 0 && made < 2 {
				t.Errorf("%d go test -c commands, want %d", made, c.commands)
			}
			if code, out, built := builds(t, dir, args...); code != wantCode || built != (wantCode != 0) {
				t.Errorf("again: exit %d, built %v\n%s", code, built, out)
			}
		})
	}
}
