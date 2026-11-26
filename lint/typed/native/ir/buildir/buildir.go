// Package buildir is staticcheck's buildir pass (v0.8.2) as vxc code: it builds the IR of a package on vxc's ir and
// returns its source functions.
package buildir

import (
	"go/types"
	"reflect"

	"github.com/versatile-sh/vxc/lint/typed/native/ir"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/ctrlflow"
)

// Debug overrides the builder mode buildir uses, when Mode is not zero.
var Debug = struct {
	Mode ir.BuilderMode
}{}

// Analyzer builds the IR of a package and returns its source functions.
var Analyzer = &analysis.Analyzer{
	Name:       "buildir",
	Doc:        "build IR for later passes",
	Run:        run,
	ResultType: reflect.TypeFor[*IR](),
	Requires:   []*analysis.Analyzer{ctrlflow.Analyzer},
}

// IR provides intermediate representation for all the source functions in the current package.
type IR struct {
	Pkg      *ir.Package
	SrcFuncs []*ir.Function
}

func run(pass *analysis.Pass) (any, error) {
	cfgs := pass.ResultOf[ctrlflow.Analyzer].(*ctrlflow.CFGs)

	mode := ir.GlobalDebug
	if Debug.Mode != 0 {
		mode = Debug.Mode
	}

	var skip func(*types.Func) bool
	if ir.SkipBodies != nil {
		skip = ir.SkipBodies(pass.Pkg)
	}
	if skip != nil {
		mode &^= ir.GlobalDebug
	}

	prog := ir.NewProgram(pass.Fset, mode|ir.LazyImports)

	prog.SetNoReturn(cfgs.NoReturn)
	if skip != nil {
		prog.SetSkipBody(skip)
	}

	for _, p := range pass.Pkg.Imports() {
		prog.CreatePackage(p, nil, nil, true)
	}

	irpkg := prog.CreatePackage(pass.Pkg, pass.Files, pass.TypesInfo, false)
	irpkg.Build()

	var addAnons func(f *ir.Function)
	funcs := make([]*ir.Function, len(irpkg.Functions))
	copy(funcs, irpkg.Functions)
	addAnons = func(f *ir.Function) {
		for _, anon := range f.AnonFuncs {
			funcs = append(funcs, anon)
			addAnons(anon)
		}
	}
	for _, fn := range irpkg.Functions {
		addAnons(fn)
	}

	return &IR{Pkg: irpkg, SrcFuncs: funcs}, nil
}
