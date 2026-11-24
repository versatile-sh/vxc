package service

import (
	"fmt"
	"go/token"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
)

func TestReportMessageEqualsSprintf(t *testing.T) {
	fset := token.NewFileSet()
	fset.AddFile("f.go", -1, 10)
	var local []port.Finding
	w := &worker{fset: fset}
	r := &reporter{w: w, local: &local, rule: "r"}
	cases := []struct {
		format string
		args   []any
	}{
		{"inline comment: delete it", nil},
		{"100% sure", nil},
		{"100%", nil},
		{"%d%%", []any{3}},
		{"use of `%s` forbidden", []any{"x"}},
		{"no verb", []any{"extra"}},
		{"", nil},
	}
	for _, c := range cases {
		r.report(1, c.format, c.args...)
		if got, want := local[len(local)-1].Message, fmt.Sprintf(c.format, c.args...); got != want {
			t.Fatalf("report(%q, %v) = %q, Sprintf %q", c.format, c.args, got, want)
		}
	}
}
