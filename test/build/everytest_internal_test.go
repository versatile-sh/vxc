package build

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWhatEveryTestBinaryImportsIsCompiledBeforeLargerPackages(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := "#!/bin/sh\nwhile [ \"$1\" != -p ]; do shift; done\necho \"$2\" >> '" + log + "'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "compile"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	g := &Graph{nodes: map[string]*Node{}}
	add := func(id string, size int, imports ...string) {
		file := strings.ReplaceAll(id, "/", "_") + ".go"
		if err := os.WriteFile(filepath.Join(dir, file), make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
		g.nodes[id] = &Node{Name: "p", listed: listed{ImportPath: id, listedVet: listedVet{Dir: dir, GoFiles: []string{file}, Imports: imports}}}
		g.order = append(g.order, id)
	}
	add("os", 1)
	add("reflect", 1)
	add("testing", 1)
	add("testing/internal/testdeps", 1)
	add("testing/internal/later", 10)
	add("m/large", 9000)
	add("m/middle", 500)
	for _, p := range []string{"m/a", "m/b"} {
		add(p, 100)
		add(p+".test", 1, p, "testing/internal/later", "testing")
	}
	g.nodes["m/a.test"].Imports = append(g.nodes["m/a.test"].Imports, "m/large", "m/middle")
	nodes, err := schedulable(g, []string{"m/a", "m/b"}, Instrument{})
	if err != nil {
		t.Fatal(err)
	}
	s := &schedBatch{work: t.TempDir(), finished: make(chan struct{}), nodes: nodes, budget: 1, graph: g, env: map[string]string{}, c: compiler{tools: dir}}
	s.start(t.Context(), g, false, Instrument{})
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(string(raw)); len(got) < 3 || !slices.Equal(got[:3], []string{"testing/internal/later", "testing", "m/large"}) {
		t.Errorf("compiled in the order %q", got)
	}
}

func TestTheListOfWhatEveryTestBinaryImportsComesFromGo(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.26\n", "a/a.go": "package a\n", "a/a_test.go": "package a\n\nimport (\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestA(t *testing.T) { t.Log(strings.ToUpper(\"a\")) }\n",
		"b/b.go": "package b\n", "b/b_test.go": "package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n", "c/c.go": "package c\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	g, err := LoadGraph(t.Context(), dir, append(os.Environ(), "GOWORK=off", "GOFLAGS="), nil, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	got := inEveryTest(g, []string{"example.com/m/a", "example.com/m/b", "example.com/m/c"}, Instrument{Cover: &Cover{Mode: "set"}})
	for _, id := range []string{"testing", "testing/internal/testdeps", "runtime/coverage"} {
		if !slices.Contains(got, id) {
			t.Errorf("%s is missing in %q", id, got)
		}
	}
	if slices.ContainsFunc(got, func(id string) bool { return id == "strings" || strings.HasPrefix(id, "example.com/") }) {
		t.Errorf("%q holds what only some binaries import", got)
	}
}
