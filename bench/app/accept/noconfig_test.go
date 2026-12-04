package accept

import (
	"slices"
	"testing"
)

func TestNoConfigVXCArgsMatchTheDefaultWorkload(t *testing.T) {
	tools := vxcTools{vxlint: Tool{Path: "vxlint"}, vxfmt: Tool{Path: "vxfmt"}}
	for _, migrate := range []bool{false, true} {
		lint, fmt := noConfigVXCArgs(tools, migrate)
		wantLint := []string{"vxlint", "-no-config", "-format", "json"}
		if migrate {
			wantLint = append(wantLint, "-delegate=false")
		}
		wantLint = append(wantLint, "-max-issues-per-linter=0", "-max-same-issues=0", ".")
		if !slices.Equal(lint, wantLint) || !slices.Equal(fmt, []string{"vxfmt", "-no-config", "-w", "."}) {
			t.Fatalf("migrate=%t, lint=%v, fmt=%v", migrate, lint, fmt)
		}
	}
}
