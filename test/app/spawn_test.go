package app_test

import (
	"fmt"
	"strings"
	"testing"
)

var spawner = map[string]string{
	"go.mod":           "module example.com/s\n\ngo 1.22\n",
	"s/s.go":           "package s\n",
	"s/testdata/ok.sh": "exit 0\n",
	"s/s_test.go":      "package s\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestScript(t *testing.T) {\n\tif err := exec.Command(\"sh\", \"testdata/ok.sh\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	"q/q.go":           "package q\n",
	"q/q_test.go":      "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) {}\n",
	"cmd/m/main.go":    "package main\n\nimport \"example.com/s/mdep\"\n\nfunc main() { mdep.Run() }\n",
	"mdep/mdep.go":     "package mdep\n\nfunc Run() {}\n",
}

func TestSpawnerResultIsReusedWhileWhatItsSubprocessesCanReadIsUnchanged(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, spawner)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	cache := t.TempDir()
	args := []string{"-all", "-cache", cache}
	if code, out, errOut := run(t, dir, args...); code != 0 || strings.Contains(out, "(cached)") {
		t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
	}
	code, out, _ := run(t, dir, args...)
	if code != 0 || !strings.Contains(out, "ok  \texample.com/s/s\t(cached)") {
		t.Fatalf("an unchanged tree must answer a spawner from the cache: code %d out %q", code, out)
	}
	const cached = "ok  \texample.com/s/s\t(cached)"
	for i := range 2 {
		write(t, dir, map[string]string{"q/q.go": fmt.Sprintf("package q\n\nvar X = %d\n", i)})
		if code, out, _ := run(t, dir, args...); code != 0 || !strings.Contains(out, cached) {
			t.Fatalf("a Go file of a package no binary links changes: the spawner must stay cached: code %d out %q", code, out)
		}
	}
	steps := []struct {
		name  string
		files map[string]string
	}{
		{"a script the subprocess runs changes", map[string]string{"s/testdata/ok.sh": "echo changed\n"}},
		{"a main package changes", map[string]string{"cmd/m/main.go": "package main\n\nimport \"example.com/s/mdep\"\n\nfunc main() { mdep.Run(); mdep.Run() }\n"}},
		{"a package a main package imports changes", map[string]string{"mdep/mdep.go": "package mdep\n\nfunc Run() { _ = 1 }\n"}},
		{"a file outside every package appears", map[string]string{"scripts/new.sh": "echo\n"}},
	}
	for _, s := range steps {
		write(t, dir, s.files)
		code, out, _ = run(t, dir, args...)
		if strings.Contains(out, cached) || strings.Contains(out, "FAIL\texample.com/s/s\t(cached)") {
			t.Fatalf("%s: the spawner must run again: code %d out %q", s.name, code, out)
		}
	}
}
