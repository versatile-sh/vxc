package host

import (
	"strconv"

	"github.com/manuelarte/funcorder/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func funcorderLinter(s typedapi.FuncorderSettings) *analysis.Analyzer {
	a := analyzer.NewAnalyzer()
	flags := map[string]bool{
		analyzer.ConstructorCheckName:  s.Constructor == nil || *s.Constructor,
		analyzer.StructMethodCheckName: s.StructMethod == nil || *s.StructMethod,
		analyzer.AlphabeticalCheckName: s.Alphabetical,
		analyzer.FunctionCheckName:     s.Function,
	}
	for name, v := range flags {
		if err := a.Flags.Set(name, strconv.FormatBool(v)); err != nil {
			panic(err)
		}
	}
	return a
}
