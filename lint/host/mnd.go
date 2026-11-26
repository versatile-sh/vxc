package host

import (
	"flag"
	"strings"

	magic "github.com/tommy-muehle/go-mnd/v2"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func mndLinter(s typedapi.MndSettings) (*analysis.Analyzer, error) {
	a := *magic.Analyzer
	a.Flags = flag.FlagSet{}
	magic.Analyzer.Flags.VisitAll(func(f *flag.Flag) { a.Flags.String(f.Name, f.DefValue, f.Usage) })
	for k, v := range map[string][]string{"checks": s.Checks, "ignored-numbers": s.IgnoredNumbers, "ignored-files": s.IgnoredFiles, "ignored-functions": s.IgnoredFunctions} {
		if len(v) == 0 {
			continue
		}
		if err := a.Flags.Set(k, strings.Join(v, ",")); err != nil {
			return nil, err
		}
	}
	return &a, nil
}
