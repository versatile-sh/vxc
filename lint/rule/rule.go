// Package rule is the rule API of vxc: the descriptors each lint rule is declared with, one per shape of rule code.
package rule

import (
	"go/ast"
	"go/token"
	"go/types"
	"sync"

	"golang.org/x/tools/go/analysis"
)

// TextEdit replaces the source between Pos and End with NewText.
type TextEdit struct {
	Pos     token.Pos
	End     token.Pos
	NewText []byte
}

// SuggestedFix is one way to resolve a Diagnostic, as a set of edits.
type SuggestedFix struct {
	Message   string
	TextEdits []TextEdit
}

// Diagnostic is one finding of a typed rule, over the range Pos to End with Message and its suggested fixes.
type Diagnostic struct {
	Pos            token.Pos
	End            token.Pos
	Category       string
	Message        string
	SuggestedFixes []SuggestedFix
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
	p.upstream.Report(analysis.Diagnostic{Pos: d.Pos, End: d.End, Category: d.Category, Message: d.Message, SuggestedFixes: upstreamFixes(d.SuggestedFixes)})
}

func upstreamFixes(fs []SuggestedFix) []analysis.SuggestedFix {
	if fs == nil {
		return nil
	}
	out := make([]analysis.SuggestedFix, len(fs))
	for i, f := range fs {
		edits := make([]analysis.TextEdit, len(f.TextEdits))
		for j, e := range f.TextEdits {
			edits[j] = analysis.TextEdit{Pos: e.Pos, End: e.End, NewText: e.NewText}
		}
		out[i] = analysis.SuggestedFix{Message: f.Message, TextEdits: edits}
	}
	return out
}

// Reportf records one finding at pos, formatted as fmt.Sprintf does.
func (p *Pass) Reportf(pos token.Pos, format string, args ...any) {
	p.upstream.Reportf(pos, format, args...)
}

// Result returns what the analyzer a of Typed.Requires produced for this package.
func (p *Pass) Result(a *analysis.Analyzer) any { return p.upstream.ResultOf[a] }

// Analysis returns the go/analysis pass behind this one: the escape hatch for helpers not yet written against Pass.
func (p *Pass) Analysis() *analysis.Pass { return p.upstream }

var versions sync.Map

// VersionOf returns the Version of the Typed rule built under name, or "" when it has none; the cache key carries it.
func VersionOf(name string) string {
	v, _ := versions.Load(name)
	s, _ := v.(string)
	return s
}

// Typed is a rule over type-checked packages; Run is called once per package, after the analyzers in Requires ran.
// Version changes whenever the rule's findings can change, so results cached under the old rule are not reused.
type Typed struct {
	Name     string
	Version  string
	Doc      string
	URL      string
	Requires []*analysis.Analyzer
	Run      func(*Pass) error
}

// Analyzer builds the go/analysis analyzer the engine runs for the rule.
func (t Typed) Analyzer() *analysis.Analyzer {
	versions.Store(t.Name, t.Version)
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
