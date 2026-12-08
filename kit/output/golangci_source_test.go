package output_test

import (
	"bytes"
	"errors"
	"go/token"
	"testing"

	"github.com/versatile-sh/vxc/kit/output"
	"github.com/versatile-sh/vxc/kit/port"
)

func TestGolangciTextPrintsTheLineRangeAsGolangciLintDoes(t *testing.T) {
	files := map[string]string{"a.go": "package a\r\n\r\nfunc f() {\r\n\tif x {\r\n\t} else {\r\n\t}\r\n}\r\n"}
	read := func(name string) ([]byte, error) {
		if s, ok := files[name]; ok {
			return []byte(s), nil
		}
		return nil, errors.New("missing")
	}
	at := func(line, col int, r port.LineRange) port.Finding {
		return port.Finding{Pos: token.Position{Filename: "a.go", Line: line, Column: col}, Rule: "revive", Message: "m", Lines: r}
	}
	for _, c := range []struct {
		name string
		f    port.Finding
		want string
	}{
		{"range", at(5, 4, port.LineRange{From: 5, To: 6}), "a.go:5:4: m\n\t} else {\n\t}\n"},
		{"one-line range keeps the caret", at(3, 6, port.LineRange{From: 3, To: 3}), "a.go:3:6: m\nfunc f() {\n     ^\n"},
		{"no range", at(4, 2, port.LineRange{}), "a.go:4:2: m\n\tif x {\n\t^\n"},
		{"range end before its start", at(7, 0, port.LineRange{From: 7, To: 0}), "a.go:7: m\n"},
		{"range past the end of the file", at(6, 2, port.LineRange{From: 6, To: 20}), "a.go:6:2: m\n"},
		{"line 0 keeps its line", port.Finding{Pos: token.Position{Filename: "a.go", Column: 3}, Message: "m"}, "a.go:0:3: m\npackage a\n  ^\n"},
		{"line 0 without a column", port.Finding{Pos: token.Position{Filename: "a.go"}, Message: "m"}, "a.go:0: m\npackage a\n"},
		{"unreadable file", port.Finding{Pos: token.Position{Filename: "b.go", Line: 1, Column: 1}, Message: "m", Lines: port.LineRange{From: 1, To: 2}}, "b.go:1:1: m\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var b bytes.Buffer
			o := output.GolangciOptions{IssuedLines: true, Linter: func(port.Finding) string { return "" }}
			if err := output.GolangciText(&b, []port.Finding{c.f}, o, read); err != nil {
				t.Fatal(err)
			}
			if b.String() != c.want {
				t.Errorf("got %q, want %q", b.String(), c.want)
			}
		})
	}
}

func TestGolangciJSONCarriesTheLineRange(t *testing.T) {
	var b bytes.Buffer
	issues := []output.GolangciIssue{
		{Linter: "dupl", Text: "t", File: "a.go", Line: 3, Sources: []string{"x", "y"}, Lines: port.LineRange{From: 3, To: 4}},
		{Linter: "gosec", Text: "t", File: "a.go", Line: 9, Column: 2},
	}
	if err := output.WriteGolangciFormat(&b, "json", issues, output.GolangciFormatOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"SourceLines":["x","y"],"Pos":{"Filename":"a.go","Offset":0,"Line":3,"Column":0},"LineRange":{"From":3,"To":4},"ExpectNoLint"`, `"SourceLines":null,"Pos":{"Filename":"a.go","Offset":0,"Line":9,"Column":2},"ExpectNoLint"`} {
		if !bytes.Contains(b.Bytes(), []byte(want)) {
			t.Errorf("json lacks %s:\n%s", want, b.String())
		}
	}
}
