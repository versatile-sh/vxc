package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func parsed(t *testing.T, name, src string) (*vpackage, *vfile) {
	t.Helper()
	pkg := &vpackage{fset: token.NewFileSet()}
	f, err := parser.ParseFile(pkg.fset, name, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	vf := &vfile{name: name, ast: f, test: strings.HasSuffix(name, "_test.go"), unresolved: map[*ast.Ident]bool{}}
	for _, id := range f.Unresolved {
		vf.unresolved[id] = true
	}
	pkg.files = append(pkg.files, vf)
	return pkg, vf
}

func printed(t *testing.T, pkg *vpackage, vf *vfile) string {
	t.Helper()
	var buf bytes.Buffer
	if err := format.Node(&buf, pkg.fset, vf.ast); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestStripKeepsDirectivesAndTheShortDocsOfExportedSymbols(t *testing.T) {
	pkg, vf := parsed(t, "a.go", `//go:build linux

// Package a is long.
//
// It has many lines.
package a

import _ "embed"

//go:embed a.txt
var text string

// Short stays.
func Short() {} // trailing goes

// Long has
// three
// lines.
func Long() {
	// inline goes
	_ = text
}

// hidden goes.
func hidden() {}

type (
	// T is a type.
	T struct {
		// F is a field.
		F int
	}
)
`)
	vf.docs = strip(vf.ast)
	out, err := documented([]byte(printed(t, pkg, vf)), vf.docs, "// Package a is ported.", "a")
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{"//go:build linux\n", "// Package a is ported.\npackage a", "//go:embed a.txt\nvar text string", "// Short stays.\nfunc Short() {}\n", "// Long is kept from the upstream a.\nfunc Long()", "\t// T is a type.\n\tT struct {"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	for _, gone := range []string{"trailing goes", "inline goes", "hidden goes", "F is a field", "It has many lines", "three"} {
		if strings.Contains(got, gone) {
			t.Errorf("%q survived in:\n%s", gone, got)
		}
	}
	if _, err := format.Source(out); err != nil {
		t.Fatalf("the result does not parse: %v", err)
	}
}

func TestExportedMethodsOfUnexportedTypesGetNoDoc(t *testing.T) {
	pkg, vf := parsed(t, "a.go", "package a\n\ntype t struct{}\n\nfunc (t) Run() {}\n\ntype T struct{}\n\nfunc (*T) Run() {}\n")
	vf.docs = strip(vf.ast)
	out, err := documented([]byte(printed(t, pkg, vf)), vf.docs, "", "a")
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); strings.Count(got, "// Run is kept") != 1 || !strings.Contains(got, "// Run is kept from the upstream a.\nfunc (*T) Run() {}") {
		t.Fatalf("docs on the wrong methods:\n%s", got)
	}
}

func TestInitBecomesAFunctionAPackageVariableCalls(t *testing.T) {
	pkg, vf := parsed(t, "a.go", "package a\n\nvar setup int\n\nfunc init() {\n\tif setup > 0 {\n\t\treturn\n\t}\n\tsetup = func() int { return 1 }()\n}\n")
	names := withoutInit(vf.ast, topNames(vf.ast))
	got := printed(t, pkg, vf)
	if len(names) != 1 || names[0] != "setup2" {
		t.Fatalf("names = %v", names)
	}
	for _, want := range []string{"func setup2() bool {", "\t\treturn true\n\t}", "func() int { return 1 }()\n\treturn true\n}", "var _ = setup2()"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "func init()") {
		t.Errorf("func init survived:\n%s", got)
	}
}

func TestEagerRegexpsAndBigLiteralsBecomeLazyWhereOnlyRead(t *testing.T) {
	big := "map[string]bool{" + strings.Repeat(`"k": true, `, minLazyElements) + "}"
	pkg, vf := parsed(t, "a.go", `package a

import "regexp"

var re = regexp.MustCompile("a+")

var words = `+big+`

var small = map[string]bool{"k": true}

var assigned = regexp.MustCompile("b")

var early = regexp.MustCompile("c")

var first = early.String()

var Public = regexp.MustCompile("d")

var keyed = regexp.MustCompile("e")

type T struct{ keyed int }

func use(s string) bool {
	assigned = nil
	_ = T{keyed: 1}
	re := re
	return re.MatchString(s) && words[s] && small[s] && Public != nil && keyed != nil
}

func other(s string) bool { return re.MatchString(s) }
`)
	names := lazily(pkg)
	got := printed(t, pkg, vf)
	if strings.Join(names, ",") != "re,words" {
		t.Fatalf("lazy = %v, want re and words", names)
	}
	for _, want := range []string{
		"var re = sync.OnceValue(func() *regexp.Regexp {\n\treturn regexp.MustCompile(\"a+\")\n})",
		"var words = sync.OnceValue(func() map[string]bool {",
		"re := re()", "words()[s]", "return re().MatchString(s) }", "T{keyed: 1}", `"sync"`, "var keyed = regexp.MustCompile(\"e\")",
		"var assigned = regexp.MustCompile(\"b\")", "var early = regexp.MustCompile(\"c\")", "var Public = regexp.MustCompile(\"d\")",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if _, err := format.Source([]byte(got)); err != nil {
		t.Fatalf("the result does not parse: %v", err)
	}
}

func TestAVariableATestWritesStaysEager(t *testing.T) {
	pkg, _ := parsed(t, "a.go", "package a\n\nimport \"regexp\"\n\nvar re = regexp.MustCompile(\"a\")\n\nfunc use() bool { return re.MatchString(\"a\") }\n")
	f, err := parser.ParseFile(pkg.fset, "a_test.go", "package a\n\nfunc reset() { re = nil }\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	vf := &vfile{name: "a_test.go", ast: f, test: true, unresolved: map[*ast.Ident]bool{}}
	for _, id := range f.Unresolved {
		vf.unresolved[id] = true
	}
	pkg.files = append(pkg.files, vf)
	if names := lazily(pkg); len(names) != 0 {
		t.Fatalf("lazy = %v, want none: the test assigns it", names)
	}
}
