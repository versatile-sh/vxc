package host_test

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestLinters(t *testing.T) {
	for _, l := range host.Linters {
		t.Run(l.Name, func(t *testing.T) {
			if _, err := os.Stat(filepath.Join(analysistest.TestData(), "src", l.Name)); err != nil {
				t.Skip("covered by the conformance scenarios against golangci-lint")
			}
			analysistest.Run(t, analysistest.TestData(), l.Analyzer, l.Name)
		})
	}
}
