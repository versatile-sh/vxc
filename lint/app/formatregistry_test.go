package app

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/coverage"
)

func TestNativeFormattersAreVxfmtInCoverage(t *testing.T) {
	inv, err := coverage.Load()
	if err != nil {
		t.Fatal(err)
	}
	status := map[string]coverage.Status{}
	for _, l := range inv.Linters {
		if l.Kind == "formatter" {
			status[l.Name] = l.Status
		}
	}
	for _, n := range nativeFormatters {
		if status[n] != coverage.Vxfmt {
			t.Errorf("vxlint formats %s itself but lint/coverage/golangci.json marks it %q, so the option gate (bench/conformance/optionparity) never runs its settings: mark it vxfmt", n, status[n])
		}
	}
}
