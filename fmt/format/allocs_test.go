package format_test

import (
	"context"
	"testing"

	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/parser/memguard"
)

const guardPR = "versatile-sh/vxc#258"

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
	})
}
