package host

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jgautheron/goconst"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

var goconstTypes = map[string]goconst.Type{
	"assignment": goconst.Assignment, "binary": goconst.Binary, "case": goconst.Case, "return": goconst.Return,
	"call": goconst.Call, "compositelit": goconst.CompositeLit,
}

func goconstFormat(code string) string {
	if strings.Contains(code, "`") {
		return code
	}
	return fmt.Sprintf("%#q", code)
}

func goconstLinter(s typedapi.GoconstSettings) (*analysis.Analyzer, error) {
	num := func(p *int) int {
		if p == nil {
			return 3
		}
		return *p
	}
	ignoreValues := s.IgnoreStringValues
	if s.IgnoreStrings != "" {
		fmt.Fprintln(shared.Warnings, "goconst: ignore-strings is deprecated, use ignore-string-values")
		ignoreValues = append(slices.Clone(ignoreValues), s.IgnoreStrings)
	}
	cfg := &goconst.Config{
		IgnoreStrings:        ignoreValues,
		IgnoreTests:          s.IgnoreTests,
		MatchWithConstants:   shared.Or(s.MatchConstant, true),
		MinStringLength:      num(s.MinLen),
		MinOccurrences:       num(s.MinOccurrences),
		ParseNumbers:         s.Numbers,
		NumberMin:            num(s.Min),
		NumberMax:            num(s.Max),
		ExcludeTypes:         map[goconst.Type]bool{},
		FindDuplicates:       s.FindDuplicates,
		EvalConstExpressions: s.EvalConstExpressions,
		IgnoreFunctions:      s.IgnoreFunctions,
		IgnoreMapKeys:        s.IgnoreMapKeys,
	}
	for _, name := range s.ExcludeTypes {
		t, ok := goconstTypes[strings.ToLower(name)]
		if !ok {
			return nil, fmt.Errorf("unknown exclude type %q", name)
		}
		cfg.ExcludeTypes[t] = true
	}
	ignoreCalls := shared.Or(s.IgnoreCalls, true)
	if !ignoreCalls && len(s.ExcludeTypes) == 1 && strings.EqualFold(s.ExcludeTypes[0], "call") {
		cfg.ExcludeTypes = map[goconst.Type]bool{}
	}
	if ignoreCalls && len(cfg.ExcludeTypes) == 0 {
		cfg.ExcludeTypes[goconst.Call] = true
	}
	for _, p := range ignoreValues {
		if _, err := regexp.Compile(p); err != nil {
			return nil, err
		}
	}
	return &analysis.Analyzer{
		Name: "goconst",
		Doc:  "Finds repeated strings that could be replaced by a constant",
		Run: func(pass *analysis.Pass) (any, error) {
			defer goconst.StringInternPool.Clear()
			issues, err := goconst.Run(pass.Files, pass.Fset, pass.TypesInfo, cfg)
			if err != nil {
				return nil, err
			}
			files := shared.Sources(pass)
			for _, i := range issues {
				msg := fmt.Sprintf("string %s has %d occurrences, make it a constant", goconstFormat(i.Str), i.OccurrencesCount)
				switch {
				case i.MatchingConst != "":
					msg = fmt.Sprintf("string %s has %d occurrences, but such constant %s already exists", goconstFormat(i.Str), i.OccurrencesCount, goconstFormat(i.MatchingConst))
				case i.DuplicateConst != "":
					msg = fmt.Sprintf("This constant is a duplicate of %s at %s:%d:%d", goconstFormat(i.DuplicateConst),
						shared.RelativeToWorkdir(i.DuplicatePos.Filename), i.DuplicatePos.Line, i.DuplicatePos.Column)
				}
				src, ok := files[i.Pos.Filename]
				if !ok {
					continue
				}
				if pos := src.Pos(i.Pos.Line, i.Pos.Column); pos.IsValid() {
					pass.Report(analysis.Diagnostic{Pos: pos, Message: msg})
				}
			}
			return nil, nil
		},
	}, nil
}
