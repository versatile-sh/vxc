// Package playground is the browser entry of vxc: it formats one Go source and runs the syntax rules on it, with no files and no packages.
package playground

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"slices"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
)

const filename = "playground.go"

var excluded = []string{"layout", "deny-import", "import-policy", "file-header", "adr-ref", "nolint-unused"}

// FormatOptions selects the formatter passes: gofmt -s, gofumpt and goimports in its format-only mode.
type FormatOptions struct {
	Simplify bool `json:"simplify"`
	Fumpt    bool `json:"fumpt"`
	Imports  bool `json:"imports"`
}

// FormatResult is the formatted source, or the error that stopped the formatter with its position.
type FormatResult struct {
	Out  string `json:"out"`
	Err  string `json:"err"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

// Finding is one rule finding with a 1-based line and rune column.
type Finding struct {
	Rule    string `json:"rule"`
	Message string `json:"message"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
}

// LintResult is the findings of the enabled rules in source order, or the parse error with its position.
type LintResult struct {
	Findings []Finding `json:"findings"`
	Err      string    `json:"err"`
	Line     int       `json:"line"`
	Col      int       `json:"col"`
}

// RuleInfo describes one rule the playground runs; Default is whether a run with no configuration file enables it.
type RuleInfo struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Summary  string `json:"summary"`
	URL      string `json:"url"`
	Default  bool   `json:"default"`
}

// Format formats src with the passes o selects; with none selected it runs gofmt alone.
func Format(ctx context.Context, src string, o FormatOptions) FormatResult {
	p := &format.Pipeline{Project: &gomod.Project{}, Exact: true}
	if o.Simplify {
		p.GoFmt = &format.GoFmt{Simplify: true}
	}
	if o.Fumpt {
		p.GoFumpt = &format.GoFumpt{IgnoreGoMod: true}
	}
	if o.Imports {
		p.GoImports = &format.GoImports{FormatOnly: true}
	}
	if p.GoFmt == nil && p.GoFumpt == nil && p.GoImports == nil {
		p.GoFmt = &format.GoFmt{}
	}
	res, err := p.File(ctx, filename, []byte(src), true, false)
	if err != nil {
		line, col, msg := position(err)
		return FormatResult{Err: msg, Line: line, Col: col}
	}
	return FormatResult{Out: string(res.Out)}
}

// Rules returns the rules the playground runs, in the order of vxlint.
func Rules() []RuleInfo {
	off := rules.Off()
	var out []RuleInfo
	for _, name := range rules.Names() {
		if slices.Contains(excluded, name) {
			continue
		}
		out = append(out, RuleInfo{Name: name, Category: rules.Categories[name], Summary: rules.Summaries[name], URL: rules.HelpURI(name), Default: !slices.Contains(off, name)})
	}
	return out
}

// Lint runs the enabled rules on src; a name that is not one of Rules is ignored.
func Lint(src string, enabled []string) LintResult {
	fset := token.NewFileSet()
	text := []byte(src)
	file, err := parser.ParseFile(fset, filename, text, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		line, col, msg := position(err)
		return LintResult{Findings: []Finding{}, Err: msg, Line: line, Col: col}
	}
	built, _ := rules.Build(rules.Options{})
	in := port.File{AST: file, Src: text, Path: filename, Generated: ast.IsGenerated(file)}
	found := []Finding{}
	for _, r := range built {
		if !slices.Contains(enabled, r.Name()) || slices.Contains(excluded, r.Name()) {
			continue
		}
		name := r.Name()
		report := func(pos token.Pos, format string, args ...any) {
			found = append(found, locate(fset, text, name, pos, fmt.Sprintf(format, args...)))
		}
		r.Check(in, report)
		if pr, ok := r.(port.PackageRule); ok {
			pr.CheckPackage(in, report)
		}
	}
	slices.SortStableFunc(found, func(a, b Finding) int {
		if a.Line != b.Line {
			return a.Line - b.Line
		}
		return a.Col - b.Col
	})
	return LintResult{Findings: slices.Compact(found)}
}

// JSON encodes v, one of the result types of this package, as the string the browser parses.
func JSON(v any) string {
	out, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(out)
}

func locate(fset *token.FileSet, src []byte, rule string, pos token.Pos, message string) Finding {
	p := fset.Position(pos)
	if !p.IsValid() {
		return Finding{Rule: rule, Message: message, Line: 1, Col: 1}
	}
	return Finding{Rule: rule, Message: message, Line: p.Line, Col: utf8.RuneCount(src[p.Offset-(p.Column-1):p.Offset]) + 1}
}

func position(err error) (line, col int, msg string) {
	var list scanner.ErrorList
	if errors.As(err, &list) && len(list) > 0 {
		return list[0].Pos.Line, list[0].Pos.Column, list[0].Msg
	}
	return 0, 0, err.Error()
}
