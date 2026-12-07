package app

import (
	"testing"

	fmtconfig "github.com/versatile-sh/vxc/fmt/config"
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
	if len(fmtconfig.Order) < len(nativeFormatters) {
		t.Fatalf("vxfmt's pipeline lists %d formatters, fewer than the %d vxlint reproduces", len(fmtconfig.Order), len(nativeFormatters))
	}
	for _, n := range append(append([]string{}, fmtconfig.Order...), nativeFormatters...) {
		if status[n] != coverage.Vxfmt {
			t.Errorf("vxfmt formats %s itself but lint/coverage/golangci.json marks it %q, so the option gate (bench/conformance/optionparity) never runs its settings: mark it vxfmt", n, status[n])
		}
	}
}
