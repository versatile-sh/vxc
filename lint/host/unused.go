package host

import (
	"reflect"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/unused"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func unusedLinter(s typedapi.UnusedSettings) *analysis.Analyzer {
	d := unusedDefaults
	opts := unused.Options{
		FieldWritesAreUses:     shared.Or(s.FieldWritesAreUses, d.FieldWritesAreUses),
		PostStatementsAreReads: s.PostStatementsAreReads,
		ExportedIsUsed:         d.ExportedIsUsed,
		ExportedFieldsAreUsed:  shared.Or(s.ExportedFieldsAreUsed, d.ExportedFieldsAreUsed),
		ParametersAreUsed:      shared.Or(s.ParametersAreUsed, d.ParametersAreUsed),
		LocalVariablesAreUsed:  shared.Or(s.LocalVariablesAreUsed, d.LocalVariablesAreUsed),
		GeneratedIsUsed:        shared.Or(s.GeneratedIsUsed, d.GeneratedIsUsed),
	}
	return &analysis.Analyzer{
		Name:       "unused",
		Doc:        "reports unused constants, variables, functions, types and fields, in golangci-lint's wording",
		Requires:   unused.Analyzer.Analyzer.Requires,
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			res, err := runUnused(pass, opts)
			if err != nil {
				return nil, err
			}
			files := fileIndex(pass)
			type site struct {
				file, name string
				line       int
			}
			used := map[site]bool{}
			for _, o := range res.Used {
				used[site{o.Position.Filename, o.Name, o.Position.Line}] = true
			}
			for _, o := range res.Unused {
				if used[site{o.Position.Filename, o.Name, o.Position.Line}] {
					continue
				}
				if tf, ok := files[o.Position.Filename]; ok {
					pass.Report(analysis.Diagnostic{Pos: tf.Pos(o.Position.Offset), Message: o.Kind + " " + o.Name + " is unused"})
				}
			}
			return struct{}{}, nil
		},
	}
}

var unusedDefaults = unused.DefaultOptions

var unusedGate = &optionGate{apply: func(o unused.Options) { unused.DefaultOptions = o }}

type optionWaiter struct {
	opts     unused.Options
	admitted bool
}

type optionGate struct {
	mu      sync.Mutex
	cond    *sync.Cond
	apply   func(unused.Options)
	current unused.Options
	running int
	queue   []*optionWaiter
}

func (g *optionGate) acquire(opts unused.Options) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cond == nil {
		g.cond = sync.NewCond(&g.mu)
	}
	if len(g.queue) == 0 && (g.running == 0 || g.current == opts) {
		if g.running == 0 {
			g.current = opts
			g.apply(opts)
		}
		g.running++
		return
	}
	w := &optionWaiter{opts: opts}
	g.queue = append(g.queue, w)
	for !w.admitted {
		g.cond.Wait()
	}
}

func (g *optionGate) release() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.running--
	if g.running > 0 || len(g.queue) == 0 {
		return
	}
	g.current = g.queue[0].opts
	g.apply(g.current)
	rest := g.queue[:0]
	for _, w := range g.queue {
		if w.opts == g.current {
			w.admitted = true
			g.running++
		} else {
			rest = append(rest, w)
		}
	}
	clear(g.queue[len(rest):])
	g.queue = rest
	g.cond.Broadcast()
}

func runUnused(pass *analysis.Pass, opts unused.Options) (unused.Result, error) {
	unusedGate.acquire(opts)
	defer unusedGate.release()
	shadow := *pass
	shadow.Analyzer = unused.Analyzer.Analyzer
	r, err := unused.Analyzer.Analyzer.Run(&shadow)
	if err != nil {
		return unused.Result{}, err
	}
	return r.(unused.Result), nil
}
