// Package sa4010 is staticcheck's SA4010: the result of append will never be observed anywhere.
package sa4010

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports a call to append whose result is only appended to, on a slice allocated in the function that is
// never sliced, stored or passed anywhere.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4010",
	Doc:      "The result of append will never be observed anywhere",
	URL:      "https://staticcheck.dev/docs/checks/#SA4010",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func isAppend(ins ir.Value) bool {
	call, ok := ins.(*ir.Call)
	if !ok || call.Call.IsInvoke() {
		return false
	}
	builtin, ok := call.Call.Value.(*ir.Builtin)
	return ok && builtin.Name() == "append"
}

func validateArgument(v ir.Value, seen map[ir.Value]struct{}) bool {
	if _, ok := seen[v]; ok {
		return true
	}
	seen[v] = struct{}{}
	switch v := v.(type) {
	case *ir.Phi:
		for _, edge := range v.Edges {
			if !validateArgument(edge, seen) {
				return false
			}
		}
		return true
	case *ir.Slice:
		return validateArgument(v.X, seen)
	case *ir.Const, *ir.MakeSlice, *ir.Alloc:
		return true
	case *ir.Call:
		if isAppend(v) {
			return validateArgument(v.Call.Args[0], seen)
		}
		return false
	default:
		return false
	}
}

func validateReferrers(v ir.Value, seen map[ir.Instruction]struct{}) bool {
	refs := v.Referrers()
	if refs == nil {
		return true
	}
	for _, ref := range *refs {
		if _, ok := seen[ref]; ok {
			continue
		}
		seen[ref] = struct{}{}
		switch ref.(type) {
		case *ir.Phi, *ir.Slice, *ir.MakeSlice, *ir.Alloc:
		default:
			return false
		}
		if ref, ok := ref.(ir.Value); ok && !validateReferrers(ref, seen) {
			return false
		}
	}
	return true
}

type walk struct {
	visited map[ir.Instruction]bool
	used    bool
}

func (w *walk) refs(refs []ir.Instruction) {
	for _, ref := range refs {
		if w.visited[ref] {
			continue
		}
		w.visited[ref] = true
		switch ref := ref.(type) {
		case *ir.Phi:
			w.refs(*ref.Referrers())
		case ir.Value:
			if !isAppend(ref) {
				w.used = true
			} else {
				w.refs(*ref.Referrers())
			}
		default:
			w.used = true
			return
		}
	}
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, block := range fn.Blocks {
			for _, ins := range block.Instrs {
				if val, ok := ins.(ir.Value); ok && isAppend(val) && unobserved(val, ins) {
					irreport.Report(pass, ins, "this result of append is never used, except maybe in other appends")
				}
			}
		}
	}
	return nil, nil
}

func argumentValues(arg ir.Value) (map[ir.Value]struct{}, bool) {
	seen := map[ir.Value]struct{}{}
	return seen, validateArgument(arg, seen)
}

func unobserved(val ir.Value, ins ir.Instruction) bool {
	refs := val.Referrers()
	if refs == nil {
		return false
	}
	w := &walk{visited: map[ir.Instruction]bool{}}
	w.refs(*refs)
	if w.used {
		return false
	}
	seen, ok := argumentValues(ins.(*ir.Call).Call.Args[0])
	if !ok {
		return false
	}
	seen2 := map[ir.Instruction]struct{}{}
	for k := range seen {
		if k, ok := k.(ir.Instruction); ok {
			seen2[k] = struct{}{}
		}
	}
	seen2[ins] = struct{}{}
	for v := range seen {
		if !validateReferrers(v, seen2) {
			return false
		}
	}
	return true
}
