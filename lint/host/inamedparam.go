package host

import (
	"flag"

	"github.com/macabu/inamedparam"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func inamedparamLinter(s typedapi.InamedparamSettings) (*analysis.Analyzer, error) {
	a := *inamedparam.Analyzer
	flags := flag.NewFlagSet(a.Name, flag.ContinueOnError)
	flags.Bool("skip-single-param", s.SkipSingleParam, "skip interface methods with a single unnamed parameter")
	a.Flags = *flags
	return &a, nil
}
