package output

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestTeamcityValueEscapesAndCutsLikeGolangciLint216(t *testing.T) {
	cases := []struct {
		name, attr, input, want string
	}{
		{"file_quote", "file", "q'.go", "q|'.go"},
		{"file_pipe", "file", "p|.go", "p||.go"},
		{"file_lbracket", "file", "l[.go", "l|[.go"},
		{"file_rbracket", "file", "r].go", "r|].go"},
		{"file_cr", "file", "c\rx.go", "c|rx.go"},
		{"file_lf", "file", "n\nx.go", "n|nx.go"},
		{"file_pipe_quote", "file", "|'.go", "|||'.go"},
		{"file_double_pipe", "file", "||.go", "||||.go"},
		{"file_all_specials", "file", "a'|[]\n.go", "a|'|||[|]|n.go"},
		{"file_unicode_raw", "file", "ação名.go", "ação名.go"},
		{"file_space_raw", "file", "s p.go", "s p.go"},
		{"file_tab_raw", "file", "t\tx.go", "t\tx.go"},
		{"file_dquote_raw", "file", `d"q.go`, `d"q.go`},
		{"file_u2028_raw", "file", "u x.go", "u x.go"},
		{"file_u0085_raw", "file", "u\u0085x.go", "u\u0085x.go"},
		{"message_specials", "message", "'|[]", "|'|||[|]"},
		{"message_pipe", "message", "a|b", "a||b"},
		{"message_unicode_raw", "message", "ação 名", "ação 名"},
		{"value_exact_4000", "message", strings.Repeat("a", 4000), strings.Repeat("a", 4000)},
		{"value_4001_cut", "message", strings.Repeat("a", 4001), strings.Repeat("a", 4000)},
		{"value_quotes_2001", "message", strings.Repeat("'", 2001), strings.Repeat("|'", 2000)},
		{"value_pipes_2001", "message", strings.Repeat("|", 2001), strings.Repeat("||", 2000)},
		{"value_pair_dropped_at_4000", "message", strings.Repeat("a", 3999) + "'" + strings.Repeat("a", 10), strings.Repeat("a", 3999)},
		{"value_pair_kept_ending_4000", "message", strings.Repeat("a", 3998) + "'" + "a", strings.Repeat("a", 3998) + "|'"},
		{"value_runes_not_bytes", "message", strings.Repeat("é", 4001), strings.Repeat("é", 4000)},
	}
	const header = "##teamcity[inspectionType id='x' name='x' description='x' category='Golangci-lint reports']\n"
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			msg, file := "m", "a.go"
			if c.attr == "file" {
				file = c.input
			} else {
				msg = c.input
			}
			issue := GolangciIssue{Linter: "x", Text: msg, File: file, Severity: "error", Line: 1}
			var out bytes.Buffer
			if err := WriteGolangciFormat(&out, "teamcity", []GolangciIssue{issue}, GolangciFormatOptions{}); err != nil {
				t.Fatal(err)
			}
			wantMsg, wantFile := "m", "a.go"
			if c.attr == "file" {
				wantFile = c.want
			} else {
				wantMsg = c.want
			}
			want := header + fmt.Sprintf("##teamcity[inspection typeId='x' message='%s' file='%s' line='1' SEVERITY='ERROR']\n", wantMsg, wantFile)
			if out.String() != want {
				t.Fatalf("teamcity output mismatch\n got: %q\nwant: %q", out.String(), want)
			}
		})
	}
}
