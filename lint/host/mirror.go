package host

import (
	"github.com/butuzov/mirror"
	"golang.org/x/tools/go/analysis"
)

func mirrorAnalyzer() *analysis.Analyzer {
	a := mirror.NewAnalyzer()
	if err := a.Flags.Set("with-tests", "true"); err != nil {
		panic(err)
	}
	return a
}
