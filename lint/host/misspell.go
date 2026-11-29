package host

import (
	"fmt"
	"go/token"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/golangci/misspell"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func allUnicodeLetters(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

func misspellLinter(s typedapi.MisspellSettings) (*analysis.Analyzer, error) {
	var regional []string
	switch strings.ToUpper(s.Locale) {
	case "":
	case "US":
		regional = misspell.DictAmerican
	case "UK", "GB":
		regional = misspell.DictBritish
	case "NZ", "AU", "CA":
		return nil, fmt.Errorf("unknown locale: %q", s.Locale)
	}

	var extra []string
	for _, w := range s.ExtraWords {
		if w.Typo == "" || w.Correction == "" {
			return nil, fmt.Errorf("process extra words: typo (%q) and correction (%q) fields should not be empty", w.Typo, w.Correction)
		}
		if !allUnicodeLetters(w.Typo) {
			return nil, fmt.Errorf("process extra words: the word %q in the 'typo' field should only contain letters", w.Typo)
		}
		if !allUnicodeLetters(w.Correction) {
			return nil, fmt.Errorf("process extra words: the word %q in the 'correction' field should only contain letters", w.Correction)
		}
		extra = append(extra, strings.ToLower(w.Typo), strings.ToLower(w.Correction))
	}

	ignore := slices.Clone(s.IgnoreRules)
	restricted := strings.EqualFold(s.Mode, "restricted")

	buildReplacer := sync.OnceValue(func() *misspell.Replacer {
		r := misspell.New()
		if len(regional) > 0 {
			r.AddRuleList(regional)
		}
		if len(extra) > 0 {
			r.AddRuleList(extra)
		}
		if len(ignore) > 0 {
			r.RemoveRule(ignore)
		}
		r.Compile()
		return r
	})

	return &analysis.Analyzer{
		Name: "misspell",
		Doc:  "Checks for commonly misspelled English words in Go source files.",
		Run: func(pass *analysis.Pass) (any, error) {
			r := buildReplacer()
			for _, f := range pass.Files {
				tf := pass.Fset.File(f.FileStart)
				if tf == nil {
					continue
				}
				src, err := os.ReadFile(tf.Name())
				if err != nil {
					return nil, err
				}
				var diffs []misspell.Diff
				if restricted {
					_, diffs = r.ReplaceGo(string(src))
				} else {
					_, diffs = r.Replace(string(src))
				}
				for _, d := range diffs {
					if d.Line < 1 || d.Line > tf.LineCount() {
						continue
					}
					start := tf.LineStart(d.Line) + token.Pos(d.Column)
					end := start + token.Pos(len(d.Original))
					pass.Report(analysis.Diagnostic{
						Pos:     start,
						End:     end,
						Message: fmt.Sprintf("%#q is a misspelling of %#q", d.Original, d.Corrected),
					})
				}
			}
			return nil, nil
		},
	}, nil
}
