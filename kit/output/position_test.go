package output

import (
	"go/token"
	"testing"
)

func TestAppendPositionMatchesStringAndShowsColumnZero(t *testing.T) {
	for _, p := range []token.Position{
		{}, {Filename: "a.go"}, {Line: 3}, {Line: 3, Column: 7}, {Filename: "a.go", Line: 12},
		{Filename: "dir/a.go", Line: 12, Column: 1, Offset: 40}, {Filename: "a.go", Line: -1, Column: 2},
	} {
		want := p.String()
		if p.IsValid() && p.Column == 0 {
			want += ":0"
		}
		if got := string(appendPosition(nil, p)); got != want {
			t.Errorf("appendPosition(%#v) = %q, want %q", p, got, want)
		}
	}
}
