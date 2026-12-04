package irutil

import (
	"go/ast"
	"go/types"

	_ "unsafe"

	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

// AllFunctions finds and returns the set of functions potentially needed by program prog, as determined by a simple
// linker-style reachability algorithm starting from the members and method-sets of each package.
func AllFunctions(prog *ir.Program) map[*ir.Function]bool {
	seen := make(map[*ir.Function]bool)

	var function func(fn *ir.Function)
	function = func(fn *ir.Function) {
		if !seen[fn] {
			seen[fn] = true
			var buf [10]*ir.Value
			for _, b := range fn.Blocks {
				for _, instr := range b.Instrs {
					for _, op := range instr.Operands(buf[:0]) {
						if fn, ok := (*op).(*ir.Function); ok {
							function(fn)
						}
					}
				}
			}
		}
	}

	methodsOf := func(T types.Type) {
		if !types.IsInterface(T) {
			mset := prog.MethodSets.MethodSet(T)
			for sel := range mset.Methods() {
				if sel.Obj().(*types.Func).Signature().TypeParams() == nil {
					function(prog.MethodValue(sel))
				}
			}
		}
	}

	exportedTypeHack := func(t *ir.Type) {
		if isSyntactic(t.Package()) &&
			ast.IsExported(t.Name()) &&
			!types.IsInterface(t.Type()) {
			if named, ok := t.Type().(*types.Named); ok {
				if named.TypeParams() == nil {
					methodsOf(named)
					methodsOf(types.NewPointer(named))
				}
			}
		}
	}

	for _, pkg := range prog.AllPackages() {
		for _, mem := range pkg.Members {
			switch mem := mem.(type) {
			case *ir.Function:
				function(mem)

			case *ir.Type:
				exportedTypeHack(mem)
			}
		}
	}

	for _, T := range prog.RuntimeTypes() {
		methodsOf(T)
	}

	return seen
}

// MainPackages returns the subset of the specified packages named "main" that define a main function. The result may
// include synthetic "testmain" packages.
func MainPackages(pkgs []*ir.Package) []*ir.Package {
	var mains []*ir.Package
	for _, pkg := range pkgs {
		if pkg.Pkg.Name() == "main" && pkg.Func("main") != nil {
			mains = append(mains, pkg)
		}
	}
	return mains
}

//go:linkname isSyntactic github.com/versatile-sh/vxc/lint/typed/native/ir.isSyntactic
func isSyntactic(pkg *ir.Package) bool
