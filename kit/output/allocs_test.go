package output_test

import (
	"go/token"
	"io"
	"testing"

	"github.com/versatile-sh/vxc/kit/output"
	"github.com/versatile-sh/vxc/kit/port"
)

const textCeiling = 4

func TestTextAllocationCeiling(t *testing.T) {
	findings := make([]port.Finding, 100)
	for i := range findings {
		findings[i] = port.Finding{Pos: token.Position{Filename: "pkg/file.go", Line: i + 1, Column: 3}, Rule: "clock-seam", Message: "time.Now: inject a clock"}
	}
	write := func() {
		if err := output.Write(io.Discard, "text", findings); err != nil {
			t.Fatal(err)
		}
	}
	write()
	n := testing.AllocsPerRun(100, write)
	t.Logf("text, 100 findings: %v allocations per call", n)
	if n > textCeiling {
		t.Errorf("text, 100 findings: %v allocations per call, ceiling %v set by versatile-sh/vxc#237", n, textCeiling)
	}
}
