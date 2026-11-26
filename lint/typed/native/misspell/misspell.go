// Package misspell is vxc's own port of golangci-lint's misspell linter, with the same findings as the hosted one.
// A byte scan flags the lines the upstream check can report on, and only those run the upstream replacer.
package misspell

import (
	"fmt"
	"go/token"
	"reflect"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer is misspell with golangci-lint's default settings.
var Analyzer = mustNew(typedapi.MisspellSettings{})

func mustNew(s typedapi.MisspellSettings) *analysis.Analyzer {
	a, err := New(s)
	if err != nil {
		panic(err)
	}
	return a
}

// New returns the analyzer for the settings, or the error golangci-lint gives for them.
func New(s typedapi.MisspellSettings) (*analysis.Analyzer, error) {
	var locale []string
	switch strings.ToUpper(s.Locale) {
	case "":
	case "US":
		locale = pairs(americanWords)
	case "UK", "GB":
		locale = pairs(britishWords)
	case "NZ", "AU", "CA":
		return nil, fmt.Errorf("unknown locale: %q", s.Locale)
	}
	var extra []string
	for _, w := range s.ExtraWords {
		if w.Typo == "" || w.Correction == "" {
			return nil, fmt.Errorf("process extra words: typo (%q) and correction (%q) fields should not be empty", w.Typo, w.Correction)
		}
		for _, f := range [...]struct{ field, word string }{{"typo", w.Typo}, {"correction", w.Correction}} {
			if strings.ContainsFunc(f.word, func(r rune) bool { return !unicode.IsLetter(r) }) {
				return nil, fmt.Errorf("process extra words: the word %q in the '%s' field should only contain letters", f.word, f.field)
			}
		}
		extra = append(extra, strings.ToLower(w.Typo), strings.ToLower(w.Correction))
	}
	restricted, ignore := strings.EqualFold(s.Mode, "restricted"), s.IgnoreRules
	compiled := sync.OnceValue(func() *rules {
		list := append(pairs(mainWords), locale...)
		list = append(list, extra...)
		if len(ignore) > 0 {
			list = removeRules(list, ignore)
		}
		return compile(list)
	})
	return &analysis.Analyzer{
		Name:       "misspell",
		Doc:        "reports commonly misspelled English words, with golangci-lint's misspell settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			r := compiled()
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.Pos())
				src, err := pass.ReadFile(pass.Fset.PositionFor(f.Pos(), false).Filename)
				if err != nil {
					return nil, err
				}
				var diffs []diff
				if restricted {
					diffs = r.restricted(src)
				} else {
					diffs = r.all(src)
				}
				for _, d := range diffs {
					pos := tf.LineStart(d.line) + token.Pos(d.column)
					pass.Report(analysis.Diagnostic{Pos: pos, End: pos + token.Pos(len(d.original)), Message: fmt.Sprintf("%#q is a misspelling of %#q", d.original, d.corrected)})
				}
			}
			return struct{}{}, nil
		},
	}, nil
}

// Configure builds the analyzer from a linters.settings.misspell entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.MisspellSettings]("misspell", m)
	if err != nil {
		return nil, err
	}
	return New(s)
}

func (r *rules) all(src []byte) []diff {
	var out []diff
	r.gate.flagged(src, func(start, end, line int) { r.line(string(src[start:end]), line, &out) })
	return out
}

func (r *rules) restricted(src []byte) []diff {
	found := false
	r.gate.flagged(src, func(int, int, int) { found = true })
	if !found {
		return nil
	}
	return r.goSource(string(src))
}
