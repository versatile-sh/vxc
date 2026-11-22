package mutate_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/mutate"
)

const lib = `package lib

// Add sums two numbers.
func Add(a, b int) int {
	return a + b
}

func hidden() {}

// Name is documented.
func Name() string {
	return "x"
}
`

func line(src string, n int) string { return strings.Split(src, "\n")[n-1] }

func apply(t *testing.T, m mutate.Mutation, src string) string {
	t.Helper()
	got := string(m.Apply([]byte(src)))
	if _, err := parser.ParseFile(token.NewFileSet(), m.File, got, parser.ParseComments); err != nil {
		t.Fatalf("%s does not parse: %v\n%s", m.Kind, err, got)
	}
	return got
}

func TestDeleteDocRemovesTheCommentAndPointsAtTheFunction(t *testing.T) {
	ms := mutate.Find("doc-comment", mutate.Ctx{}, "lib/lib.go", []byte(lib))
	var del []mutate.Mutation
	for _, m := range ms {
		if m.Kind == "doc-comment/delete-doc" {
			del = append(del, m)
		}
	}
	if len(del) != 2 {
		t.Fatalf("%d delete-doc mutations, want 2 (Add and Name)", len(del))
	}
	got := apply(t, del[0], lib)
	if strings.Contains(got, "sums two numbers") || !strings.HasPrefix(line(got, del[0].Line), "func Add") {
		t.Errorf("line %d = %q in\n%s", del[0].Line, line(got, del[0].Line), got)
	}
	got = apply(t, del[1], lib)
	if !strings.HasPrefix(line(got, del[1].Line), "func Name") || !strings.Contains(got, "sums two numbers") {
		t.Errorf("line %d = %q in\n%s", del[1].Line, line(got, del[1].Line), got)
	}
}

func TestBodyCommentLandsOnTheFirstLineOfTheBody(t *testing.T) {
	for rule, want := range map[string]string{"doc-comment": "\t// injected comment", "adr-ref": "\t// follows " + mutate.ADRID} {
		var found int
		for _, m := range mutate.Find(rule, mutate.Ctx{}, "lib/lib.go", []byte(lib)) {
			if strings.HasSuffix(m.Kind, "delete-doc") {
				continue
			}
			found++
			if got := line(apply(t, m, lib), m.Line); got != want {
				t.Errorf("%s: line %d = %q, want %q", rule, m.Line, got, want)
			}
		}
		if found != 2 {
			t.Errorf("%s: %d body mutations, want 2 (the empty one-line hidden() has no body line)", rule, found)
		}
	}
}

func TestInjectAddsTheImportOnlyWhenMissing(t *testing.T) {
	ms := mutate.Find("clock-seam", mutate.Ctx{}, "lib/lib.go", []byte(lib))
	if len(ms) != 2 || len(ms[0].Edits) != 2 {
		t.Fatalf("mutations = %+v, want 2 with an import edit each", ms)
	}
	got := apply(t, ms[0], lib)
	if !strings.Contains(got, "import \"time\"") || line(got, ms[0].Line) != "\t_ = time.Now()" {
		t.Errorf("line %d = %q in\n%s", ms[0].Line, line(got, ms[0].Line), got)
	}
	withTime := "package lib\n\nimport \"time\"\n\n// Wait waits.\nfunc Wait() {\n\ttime.Sleep(1)\n}\n"
	ms = mutate.Find("clock-seam", mutate.Ctx{}, "lib/lib.go", []byte(withTime))
	if len(ms) != 1 || len(ms[0].Edits) != 1 || strings.Count(apply(t, ms[0], withTime), "import") != 1 {
		t.Fatalf("mutations = %+v, want one edit and no second import", ms)
	}
	env := mutate.Find("env-root", mutate.Ctx{}, "lib/lib.go", []byte(lib))
	if got := apply(t, env[0], lib); !strings.Contains(got, `import "os"`) || !strings.Contains(line(got, env[0].Line), `os.Getenv("GVBENCH_INJECTED")`) {
		t.Errorf("env mutation:\n%s", got)
	}
}

func TestInjectSkipsCompositionRootsTestsClockPackagesAndShadowedNames(t *testing.T) {
	for _, file := range []string{"app/app.go", "cmd/tool/main.go", "lib/lib_test.go", "libtest/kit.go"} {
		if ms := mutate.Find("env-root", mutate.Ctx{}, file, []byte(lib)); len(ms) != 0 {
			t.Errorf("%s: %d mutations, want none", file, len(ms))
		}
	}
	if ms := mutate.Find("clock-seam", mutate.Ctx{}, "wallclock/c.go", []byte(lib)); len(ms) != 0 {
		t.Errorf("a clock package got %d mutations", len(ms))
	}
	mainPkg := strings.Replace(lib, "package lib", "package main", 1)
	if ms := mutate.Find("clock-seam", mutate.Ctx{}, "lib/lib.go", []byte(mainPkg)); len(ms) != 0 {
		t.Errorf("a main package got %d mutations", len(ms))
	}
	shadow := "package lib\n\n// F is f.\nfunc F(time int) {\n\t_ = time\n}\n"
	if ms := mutate.Find("clock-seam", mutate.Ctx{}, "lib/lib.go", []byte(shadow)); len(ms) != 0 {
		t.Errorf("a function with a local named time got %d mutations", len(ms))
	}
	aliased := "package lib\n\nimport t \"time\"\n\n// F is f.\nfunc F() {\n\t_ = t.Now\n}\n"
	if ms := mutate.Find("clock-seam", mutate.Ctx{}, "lib/lib.go", []byte(aliased)); len(ms) != 0 {
		t.Errorf("an aliased time import got %d mutations", len(ms))
	}
}

func TestLayoutImportsAForbiddenLayerFromCoreAndPort(t *testing.T) {
	ctx := mutate.Ctx{Module: "example.com/m", Dirs: []string{".", "core", "service", "port", "cmd/x", "app"}}
	core := "package core\n\n// Name is x.\nfunc Name() string { return \"x\" }\n"
	ms := mutate.Find("layout", ctx, "core/core.go", []byte(core))
	if len(ms) != 1 || ms[0].Kind != "layout/import" {
		t.Fatalf("core mutations = %+v, want the one import of service/", ms)
	}
	got := apply(t, ms[0], core)
	if line(got, ms[0].Line) != `import _ "example.com/m/service"` {
		t.Errorf("line %d = %q", ms[0].Line, line(got, ms[0].Line))
	}
	if len(mutate.Find("layout", ctx, "service/s.go", []byte(strings.Replace(core, "core", "service", 1)))) != 0 {
		t.Error("service/ may import anything, it got a layout mutation")
	}
	if len(mutate.Find("layout", mutate.Ctx{Module: "example.com/m"}, "core/core.go", []byte(core))) != 0 {
		t.Error("a corpus with no other package has nothing to import")
	}
}

func TestMapFollowsInsertionsAndDeletions(t *testing.T) {
	m := mutate.Mutation{Edits: []mutate.Edit{{At: 1, Ins: []string{"a"}}, {At: 4, Del: 2}}}
	for _, c := range []struct {
		in, want int
		ok       bool
	}{{1, 1, true}, {2, 3, true}, {4, 5, true}, {5, 0, false}, {6, 0, false}, {7, 6, true}} {
		if got, ok := m.Map(c.in); got != c.want || ok != c.ok {
			t.Errorf("Map(%d) = %d,%v want %d,%v", c.in, got, ok, c.want, c.ok)
		}
	}
}
