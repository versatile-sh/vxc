package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/token"
	"math/rand/v2"
	"net/url"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"

	"github.com/versatile-sh/vxc/kit/port"
)

var awkward = []string{"", "a/b.go", "a b/ç.go", "x:y,z%.go", "\"q\" \\ <b> & </b>", "tab\tnew\nline\r", "\x00\x1f\x7f", "\xff\xfe", "\u2028\u2029", "日本 \U0001F600", "`x` wrong", "[]"}

func awkwardFindings(r *rand.Rand) []port.Finding {
	pick := func() string { return awkward[r.IntN(len(awkward))] }
	out := make([]port.Finding, r.IntN(6))
	for i := range out {
		out[i] = port.Finding{Pos: token.Position{Filename: pick(), Line: r.IntN(9) - 1, Column: r.IntN(9) - 1}, Rule: pick(), Message: pick() + pick(), Severity: []port.Severity{port.Error, port.Warn}[r.IntN(2)]}
	}
	return out
}

func encoded(t *testing.T, v any) string {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestStreamedJSONEqualsTheEncoder(t *testing.T) {
	type finding struct {
		File     string `json:"file"`
		Line     int    `json:"line"`
		Col      int    `json:"col"`
		Rule     string `json:"rule"`
		Severity string `json:"severity"`
		Message  string `json:"message"`
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 3000 {
		in := awkwardFindings(r)
		want := make([]finding, len(in))
		for i, f := range in {
			want[i] = finding{f.Pos.Filename, f.Pos.Line, f.Pos.Column, f.Rule, f.Severity.String(), f.Message}
		}
		var got bytes.Buffer
		if err := jsonArray(&got, in); err != nil {
			t.Fatal(err)
		}
		if w := encoded(t, want); got.String() != w {
			t.Fatalf("got:\n%s\nwant:\n%s", &got, w)
		}
	}
}

func TestStreamedSarifEqualsTheEncoder(t *testing.T) {
	type artifact struct {
		URI string `json:"uri"`
	}
	type region struct {
		StartLine   int `json:"startLine"`
		StartColumn int `json:"startColumn"`
	}
	type physical struct {
		Artifact artifact `json:"artifactLocation"`
		Region   region   `json:"region"`
	}
	type location struct {
		Physical physical `json:"physicalLocation"`
	}
	type result struct {
		RuleID              string            `json:"ruleId"`
		RuleIndex           int               `json:"ruleIndex"`
		Level               string            `json:"level"`
		Message             sarifText         `json:"message"`
		Locations           []location        `json:"locations"`
		PartialFingerprints map[string]string `json:"partialFingerprints,omitempty"`
	}
	type run struct {
		Tool    sarifTool `json:"tool"`
		Results []result  `json:"results"`
	}
	type log struct {
		Schema  string `json:"$schema"`
		Version string `json:"version"`
		Runs    []run  `json:"runs"`
	}
	src := []byte("package a\n\n\nfunc f() {}\n")
	hashes := LineHashes(src)
	meta := Meta{Version: "v1.2.3", ReadFile: func(name string) ([]byte, error) {
		if name == "" {
			return nil, errors.New("unreadable")
		}
		return src, nil
	}}
	r := rand.New(rand.NewPCG(3, 4))
	for range 3000 {
		in := awkwardFindings(r)
		var got bytes.Buffer
		if err := sarif(&got, in, meta); err != nil {
			t.Fatal(err)
		}
		var head log
		if err := json.Unmarshal(got.Bytes(), &head); err != nil {
			t.Fatalf("%v\n%s", err, &got)
		}
		rules := head.Runs[0].Tool.Driver.Rules
		want := make([]result, len(in))
		for i, f := range in {
			line := max(f.Pos.Line, 1)
			want[i] = result{
				RuleID:    f.Rule,
				RuleIndex: slices.IndexFunc(rules, func(k sarifRule) bool { return k.ID == string([]rune(f.Rule)) }),
				Level:     f.Severity.String(),
				Message:   sarifText{f.Message},
				Locations: []location{{physical{artifact{(&url.URL{Path: filepath.ToSlash(f.Pos.Filename)}).String()}, region{line, max(f.Pos.Column, 1)}}}},
			}
			if f.Pos.Filename != "" && line <= len(hashes) {
				want[i].PartialFingerprints = map[string]string{"primaryLocationLineHash": hashes[line-1]}
			}
		}
		head.Runs[0].Results = want
		if w := encoded(t, head); got.String() != w {
			t.Fatalf("got:\n%s\nwant:\n%s", &got, w)
		}
	}
}

func TestLineHashesReadUTF16Units(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	parts := []string{"a", "b c", "\t", "\n", "\r\n", "\r", "é", "日", "\U0001F600", "\xff", "\xed\xa0\x80", "func f() {}\n"}
	for range 3000 {
		var src []byte
		for range r.IntN(300) {
			src = append(src, parts[r.IntN(len(parts))]...)
		}
		h := newLineHasher(0)
		for _, u := range utf16.Encode([]rune(string(src))) {
			h.char(uint64(u))
		}
		if got, want := hashLines(src), h.finish(); !slices.Equal(got, want) {
			t.Fatalf("%q: %v, want %v", src, got, want)
		}
	}
}

type largestWrite int

func (l *largestWrite) Write(b []byte) (int, error) {
	*l = max(*l, largestWrite(len(b)))
	return len(b), nil
}

func TestReportsAreWrittenInPieces(t *testing.T) {
	in := make([]port.Finding, 20000)
	for i := range in {
		in[i] = port.Finding{Pos: token.Position{Filename: "a.go", Line: i + 1, Column: 1}, Rule: "r", Message: "m"}
	}
	for name, write := range map[string]func(*largestWrite) error{
		"json":  func(w *largestWrite) error { return jsonArray(w, in) },
		"sarif": func(w *largestWrite) error { return sarif(w, in, Meta{}) },
	} {
		var w largestWrite
		if err := write(&w); err != nil {
			t.Fatal(err)
		}
		if w == 0 || w > 128<<10 {
			t.Errorf("%s: the largest write holds %d bytes", name, w)
		}
	}
}
