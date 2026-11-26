package host_test

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestExptostd(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "exptostd" })
	analysistest.Run(t, analysistest.TestData(), host.Linters[i].Analyzer, "exptostd")
}
