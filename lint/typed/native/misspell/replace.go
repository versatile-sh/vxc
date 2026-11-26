package misspell

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"text/scanner"
)

var wordRegexp = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`[a-zA-Z0-9']+`) })

type diff struct {
	line, column        int
	original, corrected string
}

type rules struct {
	replacements []string
	gate         *gate
	engine       *stringReplacer
	corrected    map[string]string
	once         sync.Once
}

func inArray(haystack []string, needle string) bool {
	return slices.ContainsFunc(haystack, func(word string) bool {
		return strings.EqualFold(needle, word)
	})
}

func removeRules(replacements, ignore []string) []string {
	out := make([]string, 0, len(replacements))
	for i := 0; i < len(replacements); i += 2 {
		if inArray(ignore, replacements[i]) {
			continue
		}
		out = append(out, replacements[i:i+2]...)
	}
	return out
}

func compile(replacements []string) *rules {
	r := &rules{replacements: replacements}
	r.gate = newGate(replacements)
	return r
}

func (r *rules) exact() (*stringReplacer, map[string]string) {
	r.once.Do(func() {
		r.corrected = make(map[string]string, len(r.replacements)/2)
		for i := 0; i < len(r.replacements); i += 2 {
			r.corrected[r.replacements[i]] = r.replacements[i+1]
		}
		r.engine = newStringReplacer(r.replacements...)
	})
	return r.engine, r.corrected
}

func (r *rules) line(s string, n int, out *[]diff) {
	eng, _ := r.exact()
	if eng.Replace(s) == s {
		return
	}
	r.recheck(s, n, out)
}

func (r *rules) recheck(s string, lineNum int, out *[]diff) {
	eng, corrected := r.exact()
	redacted := removeNotWords(s)
	for _, ab := range wordRegexp().FindAllStringIndex(redacted, -1) {
		word := s[ab[0]:ab[1]]
		newword := eng.Replace(word)
		if newword == word {
			continue
		}

		if caseStyle(word) == caseUnknown {
			continue
		}
		if stringEqualFold(corrected[strings.ToLower(word)], newword) {
			*out = append(*out, diff{line: lineNum, column: ab[0], original: word, corrected: newword})
		}
	}
}

func (r *rules) goSource(input string) []diff {
	eng, _ := r.exact()
	var s scanner.Scanner
	s.Init(strings.NewReader(input))
	s.Error = func(*scanner.Scanner, string) {}
	s.Mode = scanner.ScanIdents | scanner.ScanFloats | scanner.ScanChars | scanner.ScanStrings | scanner.ScanRawStrings | scanner.ScanComments
	lastPos := 0
	var output strings.Builder
Loop:
	for {
		switch s.Scan() {
		case scanner.Comment:
			origComment := s.TokenText()
			newComment := eng.Replace(origComment)
			if origComment != newComment {

				offset := s.Pos().Offset
				output.WriteString(input[lastPos : offset-len(origComment)])
				output.WriteString(newComment)
				lastPos = offset
			}
		case scanner.EOF:
			break Loop
		}
	}
	if lastPos == 0 {
		return nil
	}
	if lastPos < len(input) {
		output.WriteString(input[lastPos:])
	}
	var diffs []diff
	outlines := strings.SplitAfter(output.String(), "\n")
	for i, in := range strings.SplitAfter(input, "\n") {
		if in == outlines[i] {
			continue
		}
		r.recheck(in, i+1, &diffs)
	}
	return diffs
}
