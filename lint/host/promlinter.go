package host

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/promhost"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func promlinterLinter() Linter {
	build := func(s typedapi.PromlinterSettings) (*analysis.Analyzer, error) { return promhost.Analyzer(s), nil }
	return looseLinter("promlinter", defaultOf("promlinter", typedapi.DecodePromlinter, build), typedapi.DecodePromlinter, build)
}
