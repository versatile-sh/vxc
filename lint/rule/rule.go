// Package rule is the rule API of vxc: the descriptors each lint rule is declared with, one per shape of rule code.
package rule

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Diagnostic is one finding of a typed rule, over the range Pos to End with Message.
type Diagnostic struct {
	Pos      token.Pos
	End      token.Pos
	Category string
	Message  string
}

// Pass is what a typed rule reads of one type-checked package and reports into.
type Pass struct {
	Fset      *token.FileSet
	Files     []*ast.File
	Pkg       *types.Package
	TypesInfo *types.Info
	upstream  *analysis.Pass
}

// Report records one finding of the package.
func (p *Pass) Report(d Diagnostic) {
	p.upstream.Report(analysis.Diagnostic{Pos: d.Pos, End: d.End, Category: d.Category, Message: d.Message})
}

// Result returns what the analyzer a of Typed.Requires produced for this package.
func (p *Pass) Result(a *analysis.Analyzer) any { return p.upstream.ResultOf[a] }

// Analysis returns the go/analysis pass behind this one: the escape hatch for helpers not yet written against Pass.
func (p *Pass) Analysis() *analysis.Pass { return p.upstream }

// Typed is a rule over type-checked packages; Run is called once per package, after the analyzers in Requires ran.
type Typed struct {
	Name     string
	Doc      string
	URL      string
	Requires []*analysis.Analyzer
	Run      func(*Pass) error
}

// Analyzer builds the go/analysis analyzer the engine runs for the rule.
func (t Typed) Analyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     t.Name,
		Doc:      t.Doc,
		URL:      t.URL,
		Requires: t.Requires,
		Run: func(pass *analysis.Pass) (any, error) {
			return nil, t.Run(&Pass{
				Fset:      pass.Fset,
				Files:     pass.Files,
				Pkg:       pass.Pkg,
				TypesInfo: pass.TypesInfo,
				upstream:  pass,
			})
		},
	}
}

// Hosted is a linter run from its upstream go/analysis analyzer, with Configure building it from its settings when it has any.
type Hosted struct {
	Name      string
	Analyzer  *analysis.Analyzer
	Configure func(settings map[string]any) (*analysis.Analyzer, error)
}
