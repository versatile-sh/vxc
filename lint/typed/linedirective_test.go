package typed_test

import (
	"slices"
	"testing"
)

func TestALineDirectiveToANonGoFileKeepsThePhysicalPosition(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/go.mod", "module example.com/m\n\ngo 1.22\n")
	writeFile(t, dir+"/p/p.go", "package p\n\nfunc F(x int) bool {\n//line gen.tmpl:50\n\treturn x == x\n}\n\nfunc G(x int) bool {\n//line gen.go:70\n\treturn x == x\n}\n")
	got := lint(t, dir, nil, nil, "v1", "staticcheck").findings
	want := []string{
		"p/p.go:5: SA4000: identical expressions on the left and right side of the '==' operator",
		"p/gen.go:70: SA4000: identical expressions on the left and right side of the '==' operator",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}
