package typed_test

import (
	"slices"
	"testing"
)

const relatedSrc = `package r

func F(x any) int {
	switch x.(type) {
	case int:
		return x.(int)
	case string:
		return len(x.(string))
	}
	return 0
}
`

func TestRelatedInformationIsPrintedAsSeparateFindings(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/go.mod", "module example.com/m\n\ngo 1.22\n")
	writeFile(t, dir+"/r/r.go", relatedSrc)
	got := lint(t, dir, nil, nil, "v1", "staticcheck").findings
	want := []string{
		"r/r.go:4: S1034: assigning the result of this type assertion to a variable (switch x := x.(type)) could eliminate type assertions in switch cases",
		"r/r.go:6: S1034: S1034(related information): could eliminate this type assertion",
		"r/r.go:8: S1034: S1034(related information): could eliminate this type assertion",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}

func TestRelatedFindingsAtOnePositionKeepEmissionOrder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/go.mod", "module example.com/rel\n\ngo 1.22\n")
	writeFile(t, dir+"/p/c.go", "package p\n\nimport \"os\"\n\ntype myErr struct{}\n\nfunc (*myErr) Error() string { return \"x\" }\n\nfunc newErr() error {\n\tvar p *myErr\n\tif len(os.Args) > 5 {\n\t\tprintln(\"many\")\n\t}\n\treturn p\n}\n")
	writeFile(t, dir+"/p/e.go", "package p\n\nfunc E() bool {\n\treturn newErr() == nil\n}\n")
	got := lint(t, dir, nil, nil, "v1", "staticcheck").findings
	want := []string{
		"p/e.go:4: SA4023: this comparison is never true",
		"p/e.go:4: SA4023: SA4023(related information): the lhs of the comparison is the 1st return value of this function call",
		"p/e.go:4: SA4023: SA4023(related information): example.com/rel/p.newErr never returns a nil interface value",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}
