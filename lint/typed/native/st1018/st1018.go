// Package st1018 is staticcheck's ST1018: a string literal holding zero-width or control characters.
package st1018

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a string literal with Unicode format or control characters, with fixes that escape or delete them.
var Analyzer = &analysis.Analyzer{
	Name:     "ST1018",
	Doc:      "Avoid zero-width and control characters in string literals",
	URL:      "https://staticcheck.dev/docs/checks/#ST1018",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BasicLit)(nil)}, func(n ast.Node) {
		literal(pass, n.(*ast.BasicLit))
	})
	return nil, nil
}

func plain(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < 0x20 || c > 0x7e) && c != '\n' && c != '\t' && c != '\r' {
			return false
		}
	}
	return true
}

func literal(pass *analysis.Pass, lit *ast.BasicLit) {
	if lit.Kind != token.STRING {
		return
	}
	if check.Rejects(plain(lit.Value)) {
		return
	}

	type invalid struct {
		r   rune
		off int
	}
	var invalids []invalid
	hasFormat := false
	hasControl := false
	prev := rune(-1)
	const zwj = '\u200d'
	for off, r := range lit.Value {
		if unicode.Is(unicode.Cf, r) {
			switch {
			case r >= '\U000e0020' && r <= '\U000e007f', unicode.Is(unicode.Variation_Selector, r):
			case r == zwj && (unicode.Is(unicode.S, prev) || unicode.Is(unicode.Variation_Selector, prev)):
			case r == '\u0600', r == '\u0601', r == '\u0602', r == '\u0603', r == '\u0604', r == '\u0605', r == '\u0890', r == '\u0891', r == '\u08e2':
			default:
				invalids = append(invalids, invalid{r, off})
				hasFormat = true
			}
		} else if unicode.Is(unicode.Cc, r) && r != '\n' && r != '\t' && r != '\r' {
			invalids = append(invalids, invalid{r, off})
			hasControl = true
		}
		prev = r
	}

	switch len(invalids) {
	case 0:
		return
	case 1:
		var kind string
		if hasFormat {
			kind = "format"
		} else if hasControl {
			kind = "control"
		} else {
			panic("unreachable")
		}

		r := invalids[0]
		msg := fmt.Sprintf("string literal contains the Unicode %s character %U, consider using the %q escape sequence instead", kind, r.r, r.r)

		replacement := strconv.QuoteRune(r.r)
		replacement = replacement[1 : len(replacement)-1]
		edit := analysis.SuggestedFix{
			Message: fmt.Sprintf("replace %s character %U with %q", kind, r.r, r.r),
			TextEdits: []analysis.TextEdit{{
				Pos:     lit.Pos() + token.Pos(r.off),
				End:     lit.Pos() + token.Pos(r.off) + token.Pos(utf8.RuneLen(r.r)),
				NewText: []byte(replacement),
			}},
		}
		delete := analysis.SuggestedFix{
			Message: fmt.Sprintf("delete %s character %U", kind, r.r),
			TextEdits: []analysis.TextEdit{{
				Pos: lit.Pos() + token.Pos(r.off),
				End: lit.Pos() + token.Pos(r.off) + token.Pos(utf8.RuneLen(r.r)),
			}},
		}
		pass.Report(analysis.Diagnostic{Pos: lit.Pos(), End: lit.End(), Message: msg, SuggestedFixes: []analysis.SuggestedFix{edit, delete}})
	default:
		var kind string
		if hasFormat && hasControl {
			kind = "format and control"
		} else if hasFormat {
			kind = "format"
		} else if hasControl {
			kind = "control"
		} else {
			panic("unreachable")
		}

		msg := fmt.Sprintf("string literal contains Unicode %s characters, consider using escape sequences instead", kind)
		var edits []analysis.TextEdit
		var deletions []analysis.TextEdit
		for _, r := range invalids {
			replacement := strconv.QuoteRune(r.r)
			replacement = replacement[1 : len(replacement)-1]
			edits = append(edits, analysis.TextEdit{
				Pos:     lit.Pos() + token.Pos(r.off),
				End:     lit.Pos() + token.Pos(r.off) + token.Pos(utf8.RuneLen(r.r)),
				NewText: []byte(replacement),
			})
			deletions = append(deletions, analysis.TextEdit{
				Pos: lit.Pos() + token.Pos(r.off),
				End: lit.Pos() + token.Pos(r.off) + token.Pos(utf8.RuneLen(r.r)),
			})
		}
		edit := analysis.SuggestedFix{
			Message:   fmt.Sprintf("replace all %s characters with escape sequences", kind),
			TextEdits: edits,
		}
		delete := analysis.SuggestedFix{
			Message:   fmt.Sprintf("delete all %s characters", kind),
			TextEdits: deletions,
		}
		pass.Report(analysis.Diagnostic{Pos: lit.Pos(), End: lit.End(), Message: msg, SuggestedFixes: []analysis.SuggestedFix{edit, delete}})
	}
}
