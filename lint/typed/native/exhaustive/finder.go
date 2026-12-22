package exhaustive

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"sync"

	"golang.org/x/tools/go/analysis"
)

var finderAnalyzer = &analysis.Analyzer{
	Name:       "finder",
	Doc:        "find various language entities",
	Run:        runFinder,
	ResultType: reflect.TypeFor[*finderResult](),
	FactTypes:  []analysis.Fact{new(isTypeDecl)},
}

type finderResult struct {
	TypeDecls func() map[*types.TypeName]struct{}
}

func runFinder(pass *analysis.Pass) (any, error) {
	findTypeDecls(pass)

	return &finderResult{TypeDecls: sync.OnceValue(func() map[*types.TypeName]struct{} {
		allFacts := pass.AllObjectFacts()
		decls := make(map[*types.TypeName]struct{}, len(allFacts))
		for _, f := range allFacts {
			switch f.Fact.(type) {
			case *isTypeDecl:
				decls[f.Object.(*types.TypeName)] = struct{}{}
			}
		}
		return decls
	})}, nil
}

func findTypeDecls(pass *analysis.Pass) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}
			for _, spec := range genDecl.Specs {
				obj := pass.TypesInfo.Defs[spec.(*ast.TypeSpec).Name]
				tn, ok := obj.(*types.TypeName)
				if !ok {
					continue
				}
				switch tn.Type().(type) {
				case *types.Alias:
					pass.ExportObjectFact(tn, &isTypeDecl{Version: 1})
				case *types.Named:
					pass.ExportObjectFact(tn, &isTypeDecl{Version: 1})
				}
			}
		}
	}
}

var _ analysis.Fact = (*isTypeDecl)(nil)

type isTypeDecl struct{ Version int }

func (*isTypeDecl) AFact()           {}
func (f *isTypeDecl) String() string { return "typedecl" }
