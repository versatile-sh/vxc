package format_test

import (
	"context"
	"testing"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/parser/memguard"
)

const guardPR = "versatile-sh/vxc#237"

func TestAllocationCeilings(t *testing.T) {
	dir := t.TempDir()
	proj := project(t, dir)
	name := dir + "/x.go"
	file := func(p *format.Pipeline) func() {
		return func() {
			res, err := p.File(context.Background(), name, memguard.Fixture, false, false)
			if err != nil || res.Changed {
				t.Fatalf("changed=%v err=%v", res.Changed, err)
			}
		}
	}
	gofmt := &format.Pipeline{GoFmt: &format.GoFmt{Simplify: true}, Project: proj, TokenCheck: true}
	fumpt := &format.Pipeline{GoFmt: &format.GoFmt{Simplify: true}, GoFumpt: &format.GoFumpt{}, Project: proj, TokenCheck: true}
	memguard.Check(t, []memguard.Row{
		{Name: "GofmtClean on a clean file", Op: func() {
			if !format.GofmtClean(memguard.Fixture, true) {
				t.Fatal("the fixture is not gofmt -s clean")
			}
		}, Allocs: 465, Bytes: 102440, PR: guardPR, Pooled: true},
		{Name: "Pipeline.File, gofmt -s, token check", Op: file(gofmt), Allocs: 465, Bytes: 102216, PR: guardPR, Pooled: true},
		{Name: "Pipeline.File, gofmt -s and gofumpt", Op: file(fumpt), Allocs: 8142, Bytes: 327496, PR: guardPR},
	})
}
