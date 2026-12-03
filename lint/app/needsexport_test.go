package app

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/service"
)

func TestNeedsExport(t *testing.T) {
	cases := []struct {
		name    string
		in      typecheckInput
		typed   bool
		checked int
		want    bool
	}{
		{"clean typed run skips the compile", typecheckInput{}, true, 0, false},
		{"untyped linters keep it", typecheckInput{untyped: true}, true, 0, true},
		{"degraded dependency keeps it", typecheckInput{degraded: true}, true, 0, true},
		{"type error finding keeps it", typecheckInput{}, true, 1, true},
		{"load error keeps it", typecheckInput{loadErrs: []string{"x"}}, true, 0, true},
		{"parse error keeps it", typecheckInput{parseErrs: []*service.FileError{{}}}, true, 0, true},
		{"no typed linter never exports", typecheckInput{untyped: true, degraded: true}, false, 3, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.in.needsExport(c.typed, c.checked); got != c.want {
				t.Fatalf("needsExport = %v, want %v", got, c.want)
			}
		})
	}
}
