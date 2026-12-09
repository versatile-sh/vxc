package app_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type spanLine struct {
	Kind   string         `json:"kind"`
	ID     uint64         `json:"id"`
	Parent uint64         `json:"parent"`
	Phase  string         `json:"phase"`
	Name   string         `json:"name"`
	Cmd    string         `json:"cmd"`
	Args   string         `json:"args"`
	Exit   int            `json:"exit"`
	Attrs  map[string]any `json:"attrs"`
}

func spanLines(t *testing.T, path string) []spanLine {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []spanLine
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var l spanLine
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatalf("line %q: %v", sc.Text(), err)
		}
		out = append(out, l)
	}
	return out
}

func TestTheSpanTraceHasEveryPhaseAndEveryChildProcess(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"a/a.go": "package a\n\nfunc A() int { return 1 + 0 }\n"})
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	code, out, errOut := run(t, dir, "-since", "HEAD", "-trace-spans", path)
	if code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	if n := strings.Count(errOut, "vxtest: trace "); n != 3 {
		t.Fatalf("%d summary lines on stderr, want 3: %q", n, errOut)
	}
	lines := spanLines(t, path)
	phases, spawns, tests := map[string]bool{}, map[string]int{}, map[string]bool{}
	ids := map[uint64]bool{0: true}
	for _, l := range lines {
		ids[l.ID] = true
	}
	for _, l := range lines {
		if !ids[l.Parent] {
			t.Fatalf("record %+v has no parent in the trace", l)
		}
		switch l.Kind {
		case "span":
			phases[l.Phase] = true
			if l.Phase == "test" {
				tests[l.Name] = true
			}
		case "spawn":
			spawns[l.Cmd]++
			if l.Exit != 0 {
				t.Fatalf("spawn %+v exited %d", l, l.Exit)
			}
		}
	}
	for _, p := range []string{"startup", "git", "goenv", "load", "select", "cache", "build", "link", "test", "decode", "report"} {
		if !phases[p] {
			t.Fatalf("no %s span in %v", p, phases)
		}
	}
	if !tests["example.com/m/a"] || !tests["example.com/m/b"] {
		t.Fatalf("test spans %v, want a and b", tests)
	}
	if spawns["git"] < 2 || spawns["go"] < 2 || spawns["test2json"] != 2 || spawns["a.test"] != 1 || spawns["b.test"] != 1 {
		t.Fatalf("spawns %v: want git, go env and go test -c, one test2json and one test binary per run package", spawns)
	}
	if lines[len(lines)-1].Kind != "run" {
		t.Fatalf("last record %+v, want the run", lines[len(lines)-1])
	}
}

func TestTheSpanTraceLeavesStdoutAlone(t *testing.T) {
	dir := repo(t)
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	run(t, dir, "-all", "-no-config")
	_, plain, _ := run(t, dir, "-all", "-no-config")
	code, traced, errOut := run(t, dir, "-all", "-no-config", "-trace-spans", path)
	if code != 0 || plain != traced || !strings.Contains(traced, "(cached)") {
		t.Fatalf("stdout with the trace %q, without %q (err %q)", traced, plain, errOut)
	}
	if len(spanLines(t, path)) == 0 {
		t.Fatal("the trace file is empty")
	}
}
