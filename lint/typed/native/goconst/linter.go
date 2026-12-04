package goconst

import (
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var goconstTypes = map[string]Type{
	"assignment": Assignment, "binary": Binary, "case": Case, "return": Return,
	"call": Call, "compositelit": CompositeLit,
}

var workdir string

// SetWorkdir sets the directory the other copy of a duplicate is named relative to; empty means the process working directory.
func SetWorkdir(dir string) { workdir = dir }

// Analyzer reports what the hosted goconst reports with its default settings.
var Analyzer = mustNew(typedapi.GoconstSettings{})

// Configure builds the analyzer from a linters.settings.goconst entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.GoconstSettings]("goconst", m)
	if err != nil {
		return nil, err
	}
	return newAnalyzer(s)
}

func mustNew(s typedapi.GoconstSettings) *analysis.Analyzer {
	a, err := newAnalyzer(s)
	if err != nil {
		panic(err)
	}
	return a
}

func goconstFormat(code string) string {
	if strings.Contains(code, "`") {
		return code
	}
	return fmt.Sprintf("%#q", code)
}

func or(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}

func newAnalyzer(s typedapi.GoconstSettings) (*analysis.Analyzer, error) {
	num := func(p *int) int {
		if p == nil {
			return 3
		}
		return *p
	}
	ignoreValues := s.IgnoreStringValues
	if s.IgnoreStrings != "" {
		fmt.Fprintln(os.Stderr, "goconst: ignore-strings is deprecated, use ignore-string-values")
		ignoreValues = append(slices.Clone(ignoreValues), s.IgnoreStrings)
	}
	ignoreRegex, err := ignorePattern(ignoreValues)
	if err != nil {
		return nil, err
	}
	cfg := &Config{
		IgnoreRegex:          ignoreRegex,
		IgnoreTests:          s.IgnoreTests,
		MatchWithConstants:   or(s.MatchConstant, true),
		MinStringLength:      num(s.MinLen),
		MinOccurrences:       num(s.MinOccurrences),
		ParseNumbers:         s.Numbers,
		NumberMin:            num(s.Min),
		NumberMax:            num(s.Max),
		ExcludeTypes:         map[Type]bool{},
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
	ignoreCalls := or(s.IgnoreCalls, true)
	if !ignoreCalls && len(s.ExcludeTypes) == 1 && strings.EqualFold(s.ExcludeTypes[0], "call") {
		cfg.ExcludeTypes = map[Type]bool{}
	}
	if ignoreCalls && len(cfg.ExcludeTypes) == 0 {
		cfg.ExcludeTypes[Call] = true
	}
	return &analysis.Analyzer{
		Name: "goconst",
		Doc:  "Finds repeated strings that could be replaced by a constant",
		Run: func(pass *analysis.Pass) (any, error) {
			defer StringInternPool.Clear()
			issues := Run(pass.Files, pass.Fset, pass.TypesInfo, cfg)
			files := sources(pass)
			for _, i := range issues {
				msg := fmt.Sprintf("string %s has %d occurrences, make it a constant", goconstFormat(i.Str), i.OccurrencesCount)
				switch {
				case i.MatchingConst != "":
					msg = fmt.Sprintf("string %s has %d occurrences, but such constant %s already exists", goconstFormat(i.Str), i.OccurrencesCount, goconstFormat(i.MatchingConst))
				case i.DuplicateConst != "":
					msg = fmt.Sprintf("This constant is a duplicate of %s at %s:%d:%d", goconstFormat(i.DuplicateConst),
						relativeToWorkdir(i.DuplicatePos.Filename), i.DuplicatePos.Line, i.DuplicatePos.Column)
				}
				src, ok := files[i.Pos.Filename]
				if !ok {
					continue
				}
				if pos := src.pos(i.Pos.Line, i.Pos.Column); pos.IsValid() {
					pass.Report(analysis.Diagnostic{Pos: pos, Message: msg})
				}
			}
			return nil, nil
		},
	}, nil
}

func ignorePattern(patterns []string) (*regexp.Regexp, error) {
	for _, p := range patterns {
		if _, err := regexp.Compile(p); err != nil {
			return nil, err
		}
	}
	var joined string
	switch len(patterns) {
	case 0:
	case 1:
		joined = patterns[0]
	default:
		wrapped := make([]string, len(patterns))
		for i, p := range patterns {
			wrapped[i] = "(" + p + ")"
		}
		joined = strings.Join(wrapped, "|")
	}
	var re *regexp.Regexp
	var err error
	if joined != "" {
		re, err = regexp.Compile(joined)
	}
	return re, err
}

func relativeToWorkdir(name string) string {
	wd := workdir
	if wd == "" {
		var err error
		if wd, err = os.Getwd(); err != nil {
			return name
		}
	}
	if rel, err := filepath.Rel(wd, name); err == nil {
		return rel
	}
	return name
}

type source struct {
	name  string
	file  *token.File
	lines map[int]token.Pos
}

func (s *source) pos(line, col int) token.Pos {
	var pos token.Pos
	if s.lines != nil {
		p, ok := s.lines[line]
		if !ok {
			return token.NoPos
		}
		pos = p
	} else {
		if line < 1 || line > s.file.LineCount() {
			return token.NoPos
		}
		pos = s.file.LineStart(line)
	}
	if col > 1 {
		pos += token.Pos(col - 1)
	}
	return pos
}

func sources(pass *analysis.Pass) map[string]*source {
	out := map[string]*source{}
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if tf.LineCount() == 0 {
			continue
		}
		if !redirected(tf) {
			if !generatedByCgo(tf.Name()) {
				out[tf.Name()] = &source{name: tf.Name(), file: tf}
			}
			continue
		}
		for i := 1; i <= tf.LineCount(); i++ {
			p := tf.PositionFor(tf.LineStart(i), true)
			if p.Filename == tf.Name() || !strings.HasSuffix(p.Filename, ".go") || generatedByCgo(p.Filename) {
				continue
			}
			s := out[p.Filename]
			if s == nil {
				s = &source{name: p.Filename, file: tf, lines: map[int]token.Pos{}}
				out[p.Filename] = s
			}
			if s.lines == nil {
				continue
			}
			if _, seen := s.lines[p.Line]; !seen {
				s.lines[p.Line] = tf.LineStart(i)
			}
		}
	}
	return out
}

func redirected(tf *token.File) bool {
	for _, line := range []int{min(2, tf.LineCount()), tf.LineCount()} {
		if tf.PositionFor(tf.LineStart(line), true).Filename != tf.Name() {
			return true
		}
	}
	return false
}

func generatedByCgo(name string) bool { return strings.HasPrefix(filepath.Base(name), "_cgo_") }
