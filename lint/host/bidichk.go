package host

import (
	"strings"

	"github.com/breml/bidichk/pkg/bidichk"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func bidichkLinter(s typedapi.BidichkSettings) (*analysis.Analyzer, error) {
	var runes []string
	for name, on := range map[string]bool{
		"LEFT-TO-RIGHT-EMBEDDING":    s.LeftToRightEmbedding,
		"RIGHT-TO-LEFT-EMBEDDING":    s.RightToLeftEmbedding,
		"POP-DIRECTIONAL-FORMATTING": s.PopDirectionalFormatting,
		"LEFT-TO-RIGHT-OVERRIDE":     s.LeftToRightOverride,
		"RIGHT-TO-LEFT-OVERRIDE":     s.RightToLeftOverride,
		"LEFT-TO-RIGHT-ISOLATE":      s.LeftToRightIsolate,
		"RIGHT-TO-LEFT-ISOLATE":      s.RightToLeftIsolate,
		"FIRST-STRONG-ISOLATE":       s.FirstStrongIsolate,
		"POP-DIRECTIONAL-ISOLATE":    s.PopDirectionalIsolate,
	} {
		if on {
			runes = append(runes, name)
		}
	}
	a := bidichk.NewAnalyzer()
	if err := a.Flags.Set("disallowed-runes", strings.Join(runes, ",")); err != nil {
		return nil, err
	}
	return a, nil
}
