package host

import (
	"errors"
	"fmt"
	"go/token"
	"reflect"
	"strings"
	"unicode"

	"github.com/golangci/misspell"
	"golang.org/x/tools/go/analysis"
)

type misspellWord struct {
	Typo       string `json:"typo"`
	Correction string `json:"correction"`
}

type misspellSettings struct {
	Mode        string         `json:"mode"`
	Locale      string         `json:"locale"`
	ExtraWords  []misspellWord `json:"extra-words"`
	IgnoreRules []string       `json:"ignore-rules"`
}

func misspellLinter(s misspellSettings) (*analysis.Analyzer, error) {
	r := &misspell.Replacer{Replacements: misspell.DictMain}
	switch strings.ToUpper(s.Locale) {
	case "":
	case "US":
		r.AddRuleList(misspell.DictAmerican)
	case "UK", "GB":
		r.AddRuleList(misspell.DictBritish)
	default:
		return nil, fmt.Errorf("unknown locale: %q", s.Locale)
	}
	var extra []string
	for _, w := range s.ExtraWords {
		if w.Typo == "" || w.Correction == "" {
			return nil, errors.New("extra-words need a typo and a correction")
		}
		if strings.ContainsFunc(w.Typo+w.Correction, func(r rune) bool { return !unicode.IsLetter(r) }) {
			return nil, fmt.Errorf("extra word %q -> %q has a character that is not a letter", w.Typo, w.Correction)
		}
		extra = append(extra, strings.ToLower(w.Typo), strings.ToLower(w.Correction))
	}
	if len(extra) > 0 {
		r.AddRuleList(extra)
	}
	if len(s.IgnoreRules) > 0 {
		r.RemoveRule(s.IgnoreRules)
	}
	r.Compile()
	replace := r.Replace
	if strings.EqualFold(s.Mode, "restricted") {
		replace = r.ReplaceGo
	}
	return &analysis.Analyzer{
		Name:       "misspell",
		Doc:        "reports commonly misspelled English words, with golangci-lint's misspell settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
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
