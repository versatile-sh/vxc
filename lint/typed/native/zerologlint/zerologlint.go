// Package zerologlint is the zerologlint linter of github.com/ykadowak/zerologlint, owned by vxc: a zerolog event that
// is never dispatched with Msg, Msgf, MsgFunc or Send.
package zerologlint

import (
	"cmp"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/analysis/passes/ctrlflow"
	"golang.org/x/tools/go/ssa"
)

// Analyzer reports what golangci-lint's zerologlint reports.
var Analyzer = &analysis.Analyzer{
	Name:     "zerologlint",
	Doc:      "Detects the wrong usage of `zerolog` that a user forgets to dispatch with `Send` or `Msg`",
	Run:      run,
	Requires: []*analysis.Analyzer{ctrlflow.Analyzer},
}

const (
	eventSuffix = "github.com/rs/zerolog.Event"
	eventPkg    = "github.com/rs/zerolog"
	logPkg      = "github.com/rs/zerolog/log"
	message     = "must be dispatched by Msg or Send method"
)

type posser interface {
	Pos() token.Pos
}

type callDefer interface {
	Common() *ssa.CallCommon
	Pos() token.Pos
}

type linter struct {
	eventSet    map[posser]struct{}
	deleteLater map[posser]struct{}
	recLimit    uint
}

func run(pass *analysis.Pass) (any, error) {
	if !mentionsEvent(pass.TypesInfo) {
		return nil, nil
	}
	res, err := buildssa.Analyzer.Run(pass)
	if err != nil {
		return nil, err
	}
	l := &linter{
		eventSet:    make(map[posser]struct{}),
		deleteLater: make(map[posser]struct{}),
		recLimit:    100,
	}
	for _, sf := range res.(*buildssa.SSA).SrcFuncs {
		for _, b := range sf.Blocks {
			for _, instr := range b.Instrs {
				if c, ok := instr.(*ssa.Call); ok {
					l.inspect(c)
				} else if c, ok := instr.(*ssa.Defer); ok {
					l.inspect(c)
				}
			}
		}
	}
	for k := range l.deleteLater {
		delete(l.eventSet, k)
	}
	left := make([]token.Pos, 0, len(l.eventSet))
	for k := range l.eventSet {
		left = append(left, k.Pos())
	}
	slices.SortFunc(left, func(a, b token.Pos) int { return cmp.Compare(a, b) })
	for _, p := range left {
		pass.Reportf(p, message)
	}
	return nil, nil
}

func mentionsEvent(info *types.Info) bool {
	seen := map[types.Type]bool{}
	for _, tv := range info.Types {
		if tv.Type == nil {
			continue
		}
		if _, ok := seen[tv.Type]; ok {
			continue
		}
		hit := endsWithEvent(tv.Type)
		seen[tv.Type] = hit
		if hit {
			return true
		}
	}
	return false
}

func endsWithEvent(t types.Type) bool {
	switch t := t.(type) {
	case *types.Pointer:
		return endsWithEvent(t.Elem())
	case *types.Slice:
		return endsWithEvent(t.Elem())
	case *types.Array:
		return endsWithEvent(t.Elem())
	case *types.Map:
		return endsWithEvent(t.Elem())
	case *types.Chan:
		return endsWithEvent(t.Elem())
	case *types.Signature:
		r := t.Results()
		return r.Len() == 1 && r.At(0).Name() == "" && endsWithEvent(r.At(0).Type())
	case *types.Named:
		return t.TypeArgs().Len() == 0 && isEventName(t.Obj())
	case *types.Alias:
		return isEventName(t.Obj()) || endsWithEvent(types.Unalias(t))
	}
	return false
}

func isEventName(o *types.TypeName) bool {
	return o.Name() == "Event" && o.Pkg() != nil && strings.HasSuffix(o.Pkg().Path(), eventPkg)
}

func (l *linter) inspect(cd callDefer) {
	c := cd.Common()
	if isInLogPkg(*c) || isLoggerRecv(*c) {
		if isZerologEvent(c.Value) {
			l.eventSet[cd] = struct{}{}
			return
		}
	}
	f := c.StaticCallee()
	if f == nil {
		return
	}
	if !isDispatchMethod(f) {
		shouldReturn := true
		for _, p := range f.Params {
			if isZerologEvent(p) {
				for _, b := range f.Blocks {
					for _, instr := range b.Instrs {
						switch v := instr.(type) {
						case *ssa.Call:
							if inspectDispatchInFunction(v.Common()) {
								shouldReturn = false
							}
						case *ssa.Defer:
							if inspectDispatchInFunction(v.Common()) {
								shouldReturn = false
							}
						}
					}
				}
			}
		}
		if shouldReturn {
			return
		}
	}
	for _, arg := range c.Args {
		if isZerologEvent(arg) {
			if phi, ok := arg.(*ssa.Phi); ok {
				for _, edge := range phi.Edges {
					l.dfsEdge(edge, make(map[ssa.Value]struct{}), 0)
				}
			} else {
				delete(l.eventSet, getRootSsaValue(arg))
			}
		}
	}
}

func (l *linter) dfsEdge(v ssa.Value, visit map[ssa.Value]struct{}, cnt uint) {
	if cnt > l.recLimit {
		return
	}
	cnt++
	if _, ok := visit[v]; ok {
		return
	}
	visit[v] = struct{}{}
	val := getRootSsaValue(v)
	phi, ok := val.(*ssa.Phi)
	if !ok {
		l.deleteLater[val] = struct{}{}
		return
	}
	for _, edge := range phi.Edges {
		l.dfsEdge(edge, visit, cnt)
	}
}

func inspectDispatchInFunction(cc *ssa.CallCommon) bool {
	if isDispatchMethod(cc.StaticCallee()) {
		for _, arg := range cc.Args {
			if isZerologEvent(arg) {
				return true
			}
		}
	}
	return false
}

func isInLogPkg(c ssa.CallCommon) bool {
	if v, ok := c.Value.(ssa.Member); ok {
		p := v.Package()
		if p == nil {
			return false
		}
		return strings.HasSuffix(p.Pkg.Path(), logPkg)
	}
	return false
}

func isLoggerRecv(c ssa.CallCommon) bool {
	if f, ok := c.Value.(*ssa.Function); ok {
		if recv := f.Signature.Recv(); recv != nil {
			return strings.HasSuffix(types.TypeString(recv.Type(), nil), "zerolog.Logger")
		}
	}
	return false
}

func isZerologEvent(v ssa.Value) bool {
	return strings.HasSuffix(v.Type().String(), eventSuffix)
}

func isDispatchMethod(f *ssa.Function) bool {
	if f == nil {
		return false
	}
	switch f.Name() {
	case "Send", "Msg", "Msgf", "MsgFunc":
		return true
	}
	return false
}

func getRootSsaValue(v ssa.Value) ssa.Value {
	if c, ok := v.(*ssa.Call); ok {
		v := c.Value()
		if len(v.Call.Args) == 0 {
			return v
		}
		root := v.Call.Args[0]
		if !isZerologEvent(root) {
			return v
		}
		return getRootSsaValue(root)
	}
	return v
}
