package host_test

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestTestableexamples(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "testableexamples" })
	analysistest.Run(t, analysistest.TestData(), host.Linters[i].Analyzer, "testableexamples")
}
