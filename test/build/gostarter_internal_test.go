package build

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestStartsGoSeesOnlyACallThatNamesTheGoCommand(t *testing.T) {
	for _, c := range []struct {
		name, imports, call string
		want                bool
	}{
		{"Command", `"os/exec"`, `exec.Command("go", "build")`, true},
		{"CommandContext", `"os/exec"`, `exec.CommandContext(nil, "go", "build")`, true},
		{"renamed import", `run "os/exec"`, `run.Command("go")`, true},
		{"other command", `"os/exec"`, `exec.Command("git", "go")`, false},
		{"other package", `"example.com/exec"`, `exec.Command("go")`, false},
		{"name of a context", `"os/exec"`, `exec.CommandContext(go_, "git")`, false},
		{"only a string", `"os/exec"`, `println("go", exec.ErrDot)`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			src := "package p\n\nimport " + c.imports + "\n\nfunc f() { " + c.call + " }\n"
			if err := os.WriteFile(filepath.Join(dir, "p_test.go"), []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := startsGo(Package{Dir: dir, XTestGoFiles: []string{"p_test.go"}}); got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestTheGoCommandForTestsTakesItsProcessesFromTheBudget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake go command is a shell script")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte("#!/bin/sh\necho \"$*\" >> '"+log+"'\nprintf 'example.com/m/p\\tmade by go\\n'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for budget, want := range map[int]int{1: 1, 2: 1, 3: 1, 4: 2, 16: 8} {
		s := &schedBatch{c: compiler{objs: NewObjects(t.TempDir(), time.Now)}, budget: budget, dir: dir, starters: map[string]*goStarter{"example.com/m/p": {}}}
		s.c.asked = []string{"PATH=" + dir + string(filepath.ListSeparator) + os.Getenv("PATH")}
		task := s.goTask()
		if task.Weight != want {
			t.Errorf("budget %d: go holds %d slots, want %d", budget, task.Weight, want)
		}
		if err := task.Run(t.Context()); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(log)
		if err != nil || !strings.Contains(string(raw), " -p="+strconv.Itoa(want)+" ") {
			t.Errorf("budget %d: go was started with %q, want -p=%d: %v", budget, raw, want, err)
		}
		if got := s.starters["example.com/m/p"].export; got != "made by go" {
			t.Errorf("budget %d: archive %q", budget, got)
		}
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAFirstRunStartsNoGoCommandForTests(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p_test.go"), []byte("package p\n\nimport \"os/exec\"\n\nvar _ = exec.Command(\"go\")\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	n := &Node{Name: "p", listed: listed{ImportPath: "p", listedVet: listedVet{Dir: dir}}}
	g := &Graph{nodes: map[string]*Node{"p": n}}
	pkgs := []Package{{ImportPath: "p", Dir: dir, TestGoFiles: []string{"p_test.go"}}}
	for name, c := range map[string]struct {
		std  *stdMemo
		want int
	}{
		"nothing can be remembered":          {nil, 0},
		"the standard library is not built":  {&stdMemo{}, 0},
		"the standard library is remembered": {&stdMemo{found: map[string]stdArchive{}}, 1},
	} {
		s := &schedBatch{std: c.std, c: compiler{objs: NewObjects(t.TempDir(), time.Now)}}
		if s.findGoStarters(g, pkgs, Instrument{}); len(s.starters) != c.want {
			t.Errorf("%s: %d packages for the go command, want %d", name, len(s.starters), c.want)
		}
	}
}

func TestALostGoCacheStartsNoSecondCompileOfTheClosure(t *testing.T) {
	dir, export := t.TempDir(), filepath.Join(t.TempDir(), "p-d")
	for file, body := range map[string]string{filepath.Join(dir, "p_test.go"): "package p\n\nimport \"os/exec\"\n\nvar _ = exec.Command(\"go\")\n", export: "archive"} {
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	g := &Graph{nodes: map[string]*Node{"p": {Name: "p", listed: listed{ImportPath: "p", listedVet: listedVet{Dir: dir}}}}}
	objs := NewObjects(t.TempDir(), time.Now)
	starts := func() *schedBatch {
		s := &schedBatch{std: &stdMemo{found: map[string]stdArchive{}}, c: compiler{objs: objs}}
		s.findGoStarters(g, []Package{{ImportPath: "p", Dir: dir, TestGoFiles: []string{"p_test.go"}}}, Instrument{})
		return s
	}
	first := starts()
	if len(first.starters) != 1 {
		t.Fatal("a package go never compiled for us is left to the test")
	}
	first.starters["p"].export = export
	first.noteGoArchives()
	if len(starts().starters) != 1 {
		t.Fatal("go is not started although its last archive is there")
	}
	if err := os.Remove(export); err != nil {
		t.Fatal(err)
	}
	if len(starts().starters) != 0 {
		t.Fatal("go is started beside the test although GOCACHE was emptied")
	}
	if len(starts().starters) != 1 {
		t.Fatal("one loss keeps go from being started for ever")
	}
}

func TestTheListOfGoArchivesStaysBounded(t *testing.T) {
	s := &schedBatch{c: compiler{objs: NewObjects(t.TempDir(), time.Now)}}
	made := map[string]string{}
	for i := range 3 * goMadeKept {
		made[strconv.Itoa(i)] = "a"
	}
	s.saveGoArchives(made)
	if n := len(s.goArchivesMade()); n != goMadeKept {
		t.Fatalf("%d entries kept, want %d", n, goMadeKept)
	}
}

func TestAnEmptyGoCacheIsLeftToTheTestOnTheFirstEditToo(t *testing.T) {
	dir, cache := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p_test.go"), []byte("package p\n\nimport \"os/exec\"\n\nvar _ = exec.Command(\"go\")\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cache, "0a"), 0o750); err != nil {
		t.Fatal(err)
	}
	g := &Graph{nodes: map[string]*Node{"p": {Name: "p", listed: listed{ImportPath: "p", listedVet: listedVet{Dir: dir}}}}}
	starters := func(gocache string) int {
		s := &schedBatch{std: &stdMemo{found: map[string]stdArchive{}}, env: map[string]string{"GOCACHE": gocache}, c: compiler{objs: NewObjects(t.TempDir(), time.Now)}}
		s.findGoStarters(g, []Package{{ImportPath: "p", Dir: dir, TestGoFiles: []string{"p_test.go"}}}, Instrument{})
		return len(s.starters)
	}
	if starters(cache) != 0 {
		t.Error("go is started beside the test although GOCACHE holds nothing")
	}
	if starters("") != 1 {
		t.Error("a GOCACHE nobody named counts as empty")
	}
	if err := os.WriteFile(filepath.Join(cache, "0a", "0a1b-d"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if starters(cache) != 1 {
		t.Error("go is not started although GOCACHE is in use")
	}
}
