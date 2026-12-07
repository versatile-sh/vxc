package goconst

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIgnorePattern(t *testing.T) {
	if re := ignorePattern(nil); re != nil {
		t.Fatalf("no patterns: got %v", re)
	}
	if re := ignorePattern([]string{""}); re != nil {
		t.Fatalf("one empty pattern: got %v", re)
	}
	re := ignorePattern([]string{"^a", "b$"})
	if !re.MatchString("ax") || !re.MatchString("xb") || re.MatchString("xx") {
		t.Fatalf("joined pattern %q does not match as the hosted one does", re)
	}
	if re := ignorePattern([]string{"ok", "[bad"}); re != nil {
		t.Fatalf("a pattern that does not compile once joined ignores nothing, as goconst logs it and goes on: got %q", re)
	}
	if re := ignorePattern([]string{"a)|(b", "c"}); re == nil || !re.MatchString("b") {
		t.Fatalf("goconst compiles the patterns joined, not one by one: got %v", re)
	}
}

func TestConfigureIgnoresInvalidRegex(t *testing.T) {
	a, err := Configure(map[string]any{"ignore-string-values": []any{"[bad"}})
	if err != nil || a == nil {
		t.Fatalf("golangci-lint 2.15.0 runs goconst with an invalid ignore-string-values and ignores no string: got %v", err)
	}
}

func TestNoPackageState(t *testing.T) {
	allowed := map[string]bool{"Analyzer": true, "goconstTypes": true}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, spec := range g.Specs {
				for _, n := range spec.(*ast.ValueSpec).Names {
					if !allowed[n.Name] && n.Name != "_" {
						t.Errorf("%s: package variable %s is state shared by every run of the process (a daemon serves many): keep it in the analyzer or the parser", fset.Position(n.Pos()), n.Name)
					}
				}
			}
		}
	}
}
