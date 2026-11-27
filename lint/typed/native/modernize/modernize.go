// Code generated from golang.org/x/tools@v0.52.0/go/analysis/passes/modernize/modernize.go; DO NOT EDIT.

package modernize

import (
	_ "embed"
	"go/ast"
	"go/types"
	"iter"
	"regexp"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/moreiters"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/packagepath"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/stdlib"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/analysis/analyzerutil"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/typesinternal"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

//go:embed doc.txt
var doc string

func filesUsingGoVersion(pass *analysis.Pass, version string) iter.Seq[inspector.Cursor] {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	return func(yield func(inspector.Cursor) bool) {
		for curFile := range inspect.Root().Children() {
			file := curFile.Node().(*ast.File)
			if analyzerutil.FileUsesGoVersion(pass, file, version) && !yield(curFile) {
				break
			}
		}
	}
}

func within(pass *analysis.Pass, pkgs ...string) bool {
	path := pass.Pkg.Path()
	return packagepath.MaybeStdPackage(path) &&
		moreiters.Contains(stdlib.Dependencies(pkgs...), path)
}

var (
	builtinAny     = types.Universe.Lookup("any")
	builtinLen     = types.Universe.Lookup("len")
	omitemptyRegex = regexp.MustCompile(`(?:^json| json):"[^"]*(,omitempty)(?:"|,[^"]*")\s?`)
)

func lookup(info *types.Info, cur inspector.Cursor, name string) types.Object {
	scope := typesinternal.EnclosingScope(info, cur)
	_, obj := scope.LookupParent(name, cur.Node().Pos())
	return obj
}

func is[T any](x any) bool {
	_, ok := x.(T)
	return ok
}
