package host

import (
	"fmt"
	"go/token"
	"reflect"
	"strings"
	"sync"
	"unicode"

	"github.com/golangci/misspell"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func misspellLinter(s typedapi.MisspellSettings) (*analysis.Analyzer, error) {
	r := &misspell.Replacer{Replacements: misspell.DictMain}
	switch strings.ToUpper(s.Locale) {
	case "":
	case "US":
		r.AddRuleList(misspell.DictAmerican)
	case "UK", "GB":
		r.AddRuleList(misspell.DictBritish)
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
	if len(extra) > 0 {
		r.AddRuleList(extra)
	}
	if len(s.IgnoreRules) > 0 {
		r.RemoveRule(s.IgnoreRules)
	}
	compile := sync.OnceFunc(r.Compile)
	replace := r.Replace
	if strings.EqualFold(s.Mode, "restricted") {
		replace = r.ReplaceGo
	}
	return &analysis.Analyzer{
		Name:       "misspell",
		Doc:        "reports commonly misspelled English words, with golangci-lint's misspell settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			compile()
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.Pos())
				src, err := pass.ReadFile(pass.Fset.PositionFor(f.Pos(), false).Filename)
				if err != nil {
					return nil, err
				}
				_, diffs := replace(string(src))
				for _, d := range diffs {
					pos := tf.LineStart(d.Line) + token.Pos(d.Column)
					pass.Report(analysis.Diagnostic{Pos: pos, End: pos + token.Pos(len(d.Original)), Message: fmt.Sprintf("%#q is a misspelling of %#q", d.Original, d.Corrected)})
				}
			}
			return struct{}{}, nil
		},
	}, nil
}
