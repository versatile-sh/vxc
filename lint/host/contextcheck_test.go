package host_test

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestContextcheck(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "contextcheck" })
	runWithoutSanityCheck(t, host.Linters[i].Analyzer, "contextcheckfacts")
}
