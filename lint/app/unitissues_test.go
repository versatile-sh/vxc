package app

import (
	"errors"
	"fmt"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestUnitIssuesMatchesTheSequentialScanInOrder(t *testing.T) {
	root := t.TempDir()
	var units []typecheckUnit
	for i := range 40 {
		dir := filepath.Join(root, fmt.Sprintf("p%02d", i))
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		src := "package p\n"
		if i%3 == 0 {
			src = "package p\nfunc (\n"
		}
		if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		units = append(units, typecheckUnit{pkg: listedPackage{Dir: dir, ImportPath: fmt.Sprintf("x/p%02d", i)}, files: []string{"a.go"}})
	}
	name := func(f string) string { return f }
	got := unitIssues(nil, units, name, true, nil)
	broken := 0
	for i, u := range units {
		if want := u.issues(nil, name, true, nil); !reflect.DeepEqual(got[i], want) {
			t.Fatalf("unit %d: got %v, want %v", i, got[i], want)
		}
		if len(got[i]) > 0 {
			broken++
		}
	}
	if broken != 14 {
		t.Fatalf("%d units reported a syntax error, want 14", broken)
	}
}

func TestTypecheckUnitKeepsSyntaxErrorsWithoutResolution(t *testing.T) {
	for name, src := range map[string]string{
		"unresolved identifiers": "package p\nfunc f() { goto missing; x := unknown; x := other }\n",
		"incomplete declaration": "package p\nfunc f(\nfunc g() {}\n",
		"line directive":         "package p\n//line source.go:77\nvar x = \"\\q\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "a.go")
			if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			_, before := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
			list, _ := errors.AsType[scanner.ErrorList](before)
			unit := typecheckUnit{pkg: listedPackage{Dir: dir}, files: []string{"a.go"}}
			got := unit.issues(nil, func(file string) string { return file }, true, nil)
			if len(got) != len(list) {
				t.Fatalf("got %v, previous parser returned %v", got, list)
			}
			for i, err := range list {
				if g := got[i]; g.Pos.Filename != path || g.Pos.Line != err.Pos.Line || g.Pos.Column != err.Pos.Column ||
					g.Rule != typecheckRule || g.Message != err.Msg {
					t.Errorf("finding %d: got %+v, previous parser returned %+v", i, g, err)
				}
			}
		})
	}
}
