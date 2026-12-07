package host

import (
	"fmt"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jgautheron/goconst"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func intOr(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

func parseGoconstType(name string) (goconst.Type, bool) {
	switch strings.ToLower(name) {
	case "assignment":
		return goconst.Assignment, true
	case "binary":
		return goconst.Binary, true
	case "case":
		return goconst.Case, true
	case "return":
		return goconst.Return, true
	case "call":
		return goconst.Call, true
	case "compositelit":
		return goconst.CompositeLit, true
	default:
		return 0, false
	}
}

func quoteGoconstCode(v string) string {
	switch {
	case strconv.CanBackquote(v):
		return "`" + v + "`"
	case strings.IndexByte(v, '`') >= 0:
		return v
	default:
		return strconv.Quote(v)
	}
}

const goconstIgnoreStringsWarning = `level=warning msg="[config_reader] The configuration option ` + "`linters.settings.goconst.ignore-strings`" + ` is deprecated, please use ` + "`linters.settings.goconst.ignore-string-values`" + `."`

func goconstPatternsCompile(patterns []string) bool {
	joined := strings.Join(patterns, "")
	if len(patterns) > 1 {
		wrapped := make([]string, len(patterns))
		for i, p := range patterns {
			wrapped[i] = "(" + p + ")"
		}
		joined = strings.Join(wrapped, "|")
	}
	_, err := regexp.Compile(joined)
	return err == nil
}

func goconstLinter(s typedapi.GoconstSettings) (*analysis.Analyzer, error) {
	ignoreCalls := shared.Or(s.IgnoreCalls, true)
	excluded := make(map[goconst.Type]bool)
	if len(s.ExcludeTypes) == 0 {
		if ignoreCalls {
			excluded[goconst.Call] = true
		}
	} else {
		parsed := make([]goconst.Type, 0, len(s.ExcludeTypes))
		for _, name := range s.ExcludeTypes {
			t, ok := parseGoconstType(name)
			if !ok {
				return nil, fmt.Errorf("unknown type %s", name)
			}
			parsed = append(parsed, t)
		}
		if ignoreCalls || len(parsed) != 1 || parsed[0] != goconst.Call {
			for _, t := range parsed {
				excluded[t] = true
			}
		}
	}

	patterns := slices.Clone(s.IgnoreStringValues)
	if s.IgnoreStrings != "" {
		if shared.Warnings != nil {
			fmt.Fprintln(shared.Warnings, goconstIgnoreStringsWarning)
		}
		patterns = append(patterns, s.IgnoreStrings)
	}
	if !goconstPatternsCompile(patterns) {
		patterns = nil
	}

	cfg := &goconst.Config{
		IgnoreStrings:        patterns,
		IgnoreTests:          s.IgnoreTests,
		MatchWithConstants:   shared.Or(s.MatchConstant, true),
		MinStringLength:      intOr(s.MinLen, 3),
		MinOccurrences:       intOr(s.MinOccurrences, 3),
		ParseNumbers:         s.Numbers,
		NumberMin:            intOr(s.Min, 3),
		NumberMax:            intOr(s.Max, 3),
		ExcludeTypes:         excluded,
		FindDuplicates:       s.FindDuplicates,
		EvalConstExpressions: s.EvalConstExpressions,
		IgnoreFunctions:      slices.Clone(s.IgnoreFunctions),
		IgnoreMapKeys:        s.IgnoreMapKeys,
	}

	return &analysis.Analyzer{
		Name: "goconst",
		Doc:  "Detects repeated string or numeric literals that could be replaced by constants.",
		Run: func(pass *analysis.Pass) (any, error) {
			defer goconst.StringInternPool.Clear()
			issues, err := goconst.Run(pass.Files, pass.Fset, pass.TypesInfo, cfg)
			if err != nil {
				return nil, err
			}
			sources := shared.Sources(pass)
			files := shared.Files(pass)
			for _, iss := range issues {
				var msg string
				switch {
				case iss.DuplicateConst != "":
					dupFile := filepath.ToSlash(shared.RelativeToWorkdir(iss.DuplicatePos.Filename))
					msg = fmt.Sprintf(
						"This constant is a duplicate of %s at %s:%d:%d",
						quoteGoconstCode(iss.DuplicateConst),
						dupFile,
						iss.DuplicatePos.Line,
						iss.DuplicatePos.Column,
					)
				case iss.OccurrencesCount > 0 && iss.MatchingConst != "":
					msg = fmt.Sprintf(
						"string %s has %d occurrences, but such constant %s already exists",
						quoteGoconstCode(iss.Str),
						iss.OccurrencesCount,
						quoteGoconstCode(iss.MatchingConst),
					)
				case iss.OccurrencesCount > 0:
					msg = fmt.Sprintf(
						"string %s has %d occurrences, make it a constant",
						quoteGoconstCode(iss.Str),
						iss.OccurrencesCount,
					)
				default:
					continue
				}
				var pos token.Pos
				if src := sources[iss.Pos.Filename]; src != nil {
					pos = src.Pos(iss.Pos.Line, iss.Pos.Column)
				}
				if !pos.IsValid() {
					if tf := files[iss.Pos.Filename]; tf != nil && iss.Pos.Line >= 1 && iss.Pos.Line <= tf.LineCount() {
						pos = tf.LineStart(iss.Pos.Line)
						if iss.Pos.Column > 1 {
							pos += token.Pos(iss.Pos.Column - 1)
						}
					}
				}
				if !pos.IsValid() {
					continue
				}
				pass.Report(analysis.Diagnostic{Pos: pos, Message: msg})
			}
			return nil, nil
		},
	}, nil
}
