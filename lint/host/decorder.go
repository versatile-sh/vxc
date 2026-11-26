package host

import (
	"strconv"
	"sync"

	"gitlab.com/bosi/decorder"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var decorderMu sync.Mutex

func decorderLinter(s typedapi.DecorderSettings) (*analysis.Analyzer, error) {
	flags := map[string]string{
		decorder.FlagDo:    s.Order(),
		decorder.FlagIuv:   strconv.FormatBool(s.IgnoreUnderscoreVars),
		decorder.FlagDdoc:  strconv.FormatBool(!s.CheckDecOrder),
		decorder.FlagDiffc: strconv.FormatBool(!s.CheckInitFuncFirst),
		decorder.FlagDdnc:  strconv.FormatBool(!s.CheckDecNum),
		decorder.FlagDtdnc: strconv.FormatBool(s.SkipTypeDecNum),
		decorder.FlagDcdnc: strconv.FormatBool(s.SkipConstDecNum),
		decorder.FlagDvdnc: strconv.FormatBool(s.SkipVarDecNum),
	}
	return &analysis.Analyzer{
		Name: decorder.Name,
		Doc:  decorder.Analyzer.Doc,
		Run: func(pass *analysis.Pass) (any, error) {
			decorderMu.Lock()
			defer decorderMu.Unlock()
			for name, value := range flags {
				if err := decorder.Analyzer.Flags.Set(name, value); err != nil {
					return nil, err
				}
			}
			return decorder.Analyzer.Run(pass)
		},
	}, nil
}
