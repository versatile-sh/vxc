package nolint_test

import (
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"testing"

	"github.com/versatile-sh/vxc/kit/nolint"
)

const styleSource = `package fx

import "os"

func f() {
	os.Remove("a") //nolint:errcheck
	os.Remove("a") //nolint:errcheck // why
	os.Remove("a") //nolint:errcheck //
	os.Remove("a") //nolint
	os.Remove("a") //nolint // why
	os.Remove("a") //nolint:all
	os.Remove("a") //nolint:ALL // x
	os.Remove("a") // nolint:errcheck
	os.Remove("a") //nolint:gosec
	os.Remove("a") //nolint:errcheck,govet
	os.Remove("a") //nolint:govet,errcheck
	os.Remove("a") //nolint:errcheck;x
	os.Remove("a") //nolint:all,errcheck //  why  
	os.Remove("a") //  nolint
	os.Remove("a") //nolint:errcheck,all
	os.Remove("a") //nolint:All
	os.Remove("a") //nolint:govet //  
	os.Remove("a") //nolint:errcheck , govet
	os.Remove("a") ///nolint
	os.Remove("a") //nolintx
}
`

func TestStyleMatchesNolintlint(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", styleSource, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	opts := nolint.Options{AllowUnused: true, RequireExplanation: true, RequireSpecific: true, AllowNoExplanation: []string{"errcheck"}}
	want := []string{
		"9:directive `//nolint` should mention specific linter such as `//nolint:my-linter`",
		"9:directive `//nolint` should provide explanation such as `//nolint // this is why`",
		"10:directive `//nolint // why` should mention specific linter such as `//nolint:my-linter`",
		"11:directive `//nolint:all` should mention specific linter such as `//nolint:my-linter`",
		"11:directive `//nolint:all` should provide explanation such as `//nolint:all // this is why`",
		"13:directive `// nolint:errcheck` should be written without leading space as `//nolint:errcheck`",
		"14:directive `//nolint:gosec` should provide explanation such as `//nolint:gosec // this is why`",
		"15:directive `//nolint:errcheck,govet` should provide explanation such as `//nolint:errcheck,govet // this is why`",
		"16:directive `//nolint:govet,errcheck` should provide explanation such as `//nolint:govet,errcheck // this is why`",
		"17:directive `//nolint:errcheck;x` should match `//nolint[:<comma-separated-linters>] [// <explanation>]`",
		"18:directive `//nolint:all,errcheck //  why  ` should mention specific linter such as `//nolint:my-linter`",
		"19:directive `//  nolint` should be written without leading space as `//nolint`",
		"19:directive `//  nolint` should mention specific linter such as `// nolint:my-linter`",
		"19:directive `//  nolint` should provide explanation such as `//  nolint // this is why`",
		"20:directive `//nolint:errcheck,all` should provide explanation such as `//nolint:errcheck,all // this is why`",
		"21:directive `//nolint:All` should provide explanation such as `//nolint:All // this is why`",
		"22:directive `//nolint:govet //  ` should provide explanation such as `//nolint:govet // this is why`",
		"23:directive `//nolint:errcheck , govet` should provide explanation such as `//nolint:errcheck , govet // this is why`",
	}
	var got []string
	for _, k := range nolint.ParseSource(fset, f, []byte(styleSource)).Judge(opts, func(string) bool { return false }, false) {
		got = append(got, strconv.Itoa(k.Pos.Line)+":"+k.Message)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
	if n := nolint.ParseSource(fset, f, []byte(styleSource)).Judge(nolint.Options{AllowUnused: true}, func(string) bool { return false }, false); len(n) != 3 {
		t.Fatalf("no option set reported %d findings, want the three format findings", len(n))
	}
}
