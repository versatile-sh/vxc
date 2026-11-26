package format_test

import (
	"context"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/parser/memguard"
)

const guardPR = "versatile-sh/vxc#258"

var proseComments = "package p\n\n" + strings.Repeat("// a prose line, with commas.\n// and a second one.\n\n", 200)

func TestAllocationCeilings(t *testing.T) {
	dir := t.TempDir()
	proj := project(t, dir)
	name := dir + "/x.go"
	var c format.Checker
	file := func(p *format.Pipeline) func() {
		return func() {
			res, err := p.FileWith(context.Background(), &c, name, memguard.Fixture, false, false)
			if err != nil || res.Changed {
				t.Fatalf("changed=%v err=%v", res.Changed, err)
			}
		}
	}
	gofmt := &format.Pipeline{GoFmt: &format.GoFmt{Simplify: true}, Project: proj, TokenCheck: true}
	fumpt := &format.Pipeline{GoFmt: &format.GoFmt{Simplify: true}, GoFumpt: &format.GoFumpt{}, Project: proj, TokenCheck: true}
	memguard.Check(t, []memguard.Row{
		{Name: "Checker.Clean on a clean file, warm checker", Op: func() {
			if !c.Clean(memguard.Fixture, true) {
				t.Fatal("the fixture is not gofmt -s clean")
			}
		}, Allocs: 465, Bytes: 102440, PR: "versatile-sh/vxc#241"},
		{Name: "Pipeline.File, gofmt -s, token check", Op: file(gofmt), Allocs: 465, Bytes: 102216, PR: "versatile-sh/vxc#241"},
		{Name: "Checker.FumptClean on a clean file, warm checker", Op: func() {
			if !c.FumptClean(memguard.Fixture, gofumpt.Options{}, true, true) {
				t.Fatal("the fixture is not proved gofumpt clean")
			}
		}, Allocs: 465, Bytes: 102440, PR: guardPR},
		{Name: "Pipeline.File, gofmt -s and gofumpt", Op: file(fumpt), Allocs: 466, Bytes: 102440, PR: guardPR},
		{Name: "gofumpt.File on prose comment groups", Op: func() {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "p.go", proseComments, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			gofumpt.File(fset, f, gofumpt.Options{})
		}, Allocs: 1440, Bytes: 66000, PR: "versatile-sh/vxc#663"},
	})
}
