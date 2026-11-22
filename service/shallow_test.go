package service_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/core/adrref"
	"github.com/versatile-sh/go-versatile/core/clockseam"
	"github.com/versatile-sh/go-versatile/core/denyimport"
	"github.com/versatile-sh/go-versatile/core/doccomment"
	"github.com/versatile-sh/go-versatile/core/envroot"
	"github.com/versatile-sh/go-versatile/core/forbidcall"
	"github.com/versatile-sh/go-versatile/core/layout"
	"github.com/versatile-sh/go-versatile/core/noinit"
	"github.com/versatile-sh/go-versatile/port"
	"github.com/versatile-sh/go-versatile/service"
	"github.com/versatile-sh/go-versatile/source"
)

func allRules() []port.SyntaxRule {
	return []port.SyntaxRule{doccomment.Rule{}, adrref.Rule{}, clockseam.Rule{}, envroot.Rule{}, layout.Rule{}, noinit.Rule{}, forbidcall.Rule{}, denyimport.Rule{}}
}

func goFiles(t *testing.T, roots ...string) []string {
	t.Helper()
	var files []string
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".go") {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func thisModule() service.Module {
	root, _ := filepath.Abs("..")
	return service.Module{Root: root, Path: "github.com/versatile-sh/go-versatile"}
}

func layoutModule() service.Module {
	root, _ := filepath.Abs("testdata/layout")
	return service.Module{Root: root, Path: "example.com/m"}
}

func lint(files []string, rules []port.SyntaxRule, shallow bool) service.Result {
	return lintIn(thisModule(), files, rules, shallow)
}

func lintIn(m service.Module, files []string, rules []port.SyntaxRule, shallow bool) service.Result {
	return service.Lint(files, service.Options{Rules: rules, Load: source.Load, Shallow: shallow, Module: m})
}

func sameFindings(t *testing.T, name string, files []string, rules []port.SyntaxRule) service.Result {
	t.Helper()
	return sameFindingsIn(t, thisModule(), name, files, rules)
}

func sameFindingsIn(t *testing.T, m service.Module, name string, files []string, rules []port.SyntaxRule) service.Result {
	t.Helper()
	full, shallow := lintIn(m, files, rules, false), lintIn(m, files, rules, true)
	if !slices.Equal(full.Findings, shallow.Findings) {
		t.Errorf("%s: %d findings with go/parser, %d with the shallow pass", name, len(full.Findings), len(shallow.Findings))
		for _, f := range full.Findings {
			if !slices.Contains(shallow.Findings, f) {
				t.Errorf("%s: only go/parser reports %v", name, f)
			}
		}
		for _, f := range shallow.Findings {
			if !slices.Contains(full.Findings, f) {
				t.Errorf("%s: only the shallow pass reports %v", name, f)
			}
		}
	}
	if len(full.Errors) != len(shallow.Errors) {
		t.Errorf("%s: %d errors with go/parser, %d with the shallow pass", name, len(full.Errors), len(shallow.Errors))
	}
	return shallow
}

func TestShallowPassFindsWhatGoParserFinds(t *testing.T) {
	files := goFiles(t, "testdata/shallow", "../internal/shallow/testdata", "../core", "../service", "../app", "../source", "../port")
	if len(files) < 60 {
		t.Fatalf("only %d files", len(files))
	}
	rules := allRules()
	for _, rule := range rules {
		res := sameFindings(t, rule.Name(), files, []port.SyntaxRule{rule})
		if rule.Name() == layout.Name {
			res = sameFindingsIn(t, layoutModule(), rule.Name(), goFiles(t, "testdata/layout"), []port.SyntaxRule{rule})
		}
		if len(res.Findings) == 0 {
			t.Errorf("%s: no finding in the corpus, the comparison proves nothing", rule.Name())
		}
		if res.Shallow == 0 {
			t.Errorf("%s: no file took the shallow path", rule.Name())
		}
	}
	res := sameFindings(t, "all rules", files, rules)
	if res.Shallow == 0 || res.Shallow == res.Files {
		t.Errorf("shallow files = %d of %d, want some of each path", res.Shallow, res.Files)
	}
}

func TestEveryPairOfRulesGivesTheSameFindings(t *testing.T) {
	files := goFiles(t, "testdata/shallow")
	rules := allRules()
	for i, a := range rules {
		for _, b := range rules[i+1:] {
			sameFindings(t, a.Name()+"+"+b.Name(), files, []port.SyntaxRule{a, b})
		}
	}
}

type opaque struct{ port.SyntaxRule }

func TestARuleThatHidesItsNeedsGetsAFullTree(t *testing.T) {
	files := goFiles(t, "testdata/shallow")
	res := lint(files, []port.SyntaxRule{opaque{clockseam.Rule{}}}, true)
	if res.Shallow != 0 {
		t.Fatalf("%d files took the shallow path with a rule that does not declare its needs", res.Shallow)
	}
	if want := lint(files, []port.SyntaxRule{clockseam.Rule{}}, false); !slices.Equal(want.Findings, res.Findings) {
		t.Fatal("findings differ")
	}
}

func TestShallowPathSkipsBodiesNoRuleReads(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	files := []string{
		write("a.go", "package p\n\nfunc F() {}\n"),
		write("b.go", "package p\n\nimport \"time\"\n\nfunc F() { _ = time.Now() }\n"),
		write("c.go", "package p\n\nimport \"time\"\n\nfunc F() { _ = time.Second }\n"),
	}
	res := service.Lint(files, service.Options{Rules: []port.SyntaxRule{clockseam.Rule{}}, Load: source.Load, Shallow: true})
	if res.Shallow != 2 || len(res.Findings) != 1 {
		t.Fatalf("shallow = %d, findings = %d, want 2 and 1", res.Shallow, len(res.Findings))
	}
}
