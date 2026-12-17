package typedapi_test

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestSeverityRidesTheCategoryWithoutHidingTheLineRange(t *testing.T) {
	for _, c := range []struct {
		name, category string
		lineOnly       bool
		to             int
		ranged         bool
	}{
		{"none", "", false, 0, false},
		{"range", typedapi.LinesCategory(7, false), false, 7, true},
		{"line only range", typedapi.LinesCategory(7, true), true, 7, true},
		{"line only", typedapi.LineOnly, true, 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			withSev := typedapi.WithSeverity(c.category, "medium")
			rest, sev := typedapi.SplitSeverity(withSev)
			if sev != "medium" {
				t.Fatalf("severity = %q, want medium", sev)
			}
			if c.category != "" && rest != c.category {
				t.Fatalf("category = %q, want %q", rest, c.category)
			}
			lineOnly, to, ranged := typedapi.ParseCategory(withSev)
			if lineOnly != c.lineOnly || to != c.to || ranged != c.ranged {
				t.Fatalf("ParseCategory = %v %d %v, want %v %d %v", lineOnly, to, ranged, c.lineOnly, c.to, c.ranged)
			}
		})
	}
	if got := typedapi.WithSeverity("vxc:lines:3", ""); got != "vxc:lines:3" {
		t.Fatalf("empty severity changed the category: %q", got)
	}
}
