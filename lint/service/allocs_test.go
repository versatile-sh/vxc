package service

import (
	"go/token"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/rules/clockseam"
	"github.com/versatile-sh/vxc/lint/rules/envroot"
	"github.com/versatile-sh/vxc/lint/rules/forbidcall"
	"github.com/versatile-sh/vxc/parser/memguard"
)

const visitorPR = "versatile-sh/vxc#250"

type nodeRuleRun struct {
	r     *run
	w     *worker
	tree  shallow.Tree
	rules []port.SyntaxRule
	local []port.Finding
}

func newNodeRuleRun(tb testing.TB) *nodeRuleRun {
	tb.Helper()
	nodeRules := []port.SyntaxRule{clockseam.Rule{}, envroot.Rule{}, forbidcall.Rule{}}
	r := &run{opts: Options{Rules: nodeRules, Shallow: true}, store: true, shallow: true}
	w := r.newWorker()
	in := port.File{Src: memguard.Fixture, Path: "fixture.go"}
	s, ok := w.sp.Store(in.Src)
	if !ok {
		tb.Fatal("the fixture does not parse")
	}
	base := token.Pos(s.TokenFile(w.fset, in.Path).Base())
	if w.sp.Lazy() {
		if err := w.sp.ParseBodies(w.fset, in.Path, in.Src); err != nil {
			tb.Fatal(err)
		}
	}
	return &nodeRuleRun{r: r, w: w, tree: shallow.NewTree(in, s, base, true, &w.res), rules: nodeRules}
}

func (n *nodeRuleRun) once() {
	n.w.res.Reset()
	n.local = n.local[:0]
	n.r.storeRules(n.w, n.tree, n.rules, &n.local)
}

func BenchmarkNodeRules(b *testing.B) {
	n := newNodeRuleRun(b)
	b.ReportAllocs()
	for b.Loop() {
		n.once()
	}
}

func TestAllocationCeilings(t *testing.T) {
	n := newNodeRuleRun(t)
	in := port.File{Src: memguard.Fixture, Path: "fixture.go"}
	every := &run{opts: Options{Rules: slices.DeleteFunc(rules.Default(), func(r port.SyntaxRule) bool { return slices.Contains(rules.OptIn, r.Name()) }), Shallow: true}, store: true, shallow: true}
	ew := every.newWorker()
	memguard.Check(t, []memguard.Row{
		{Name: "storeRules, the three node rules on a full tree", Op: n.once, Allocs: 26, Bytes: 592, PR: visitorPR},
		{Name: "checkStore, every default rule, warm worker", Op: func() {
			f := in
			if _, err := every.checkStore(ew, &f); err != nil {
				t.Fatal(err)
			}
		}, Allocs: 36, RaceAllocs: 66, Bytes: 5336, PR: visitorPR},
	})
}
