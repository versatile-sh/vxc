package host

import (
	"strconv"

	"github.com/sashamelentyev/usestdlibvars/pkg/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func usestdlibvarsLinter(s typedapi.UsestdlibvarsSettings) (*analysis.Analyzer, error) {
	a := analyzer.New()
	for name, on := range map[string]bool{
		analyzer.HTTPMethodFlag:         shared.Or(s.HTTPMethod, true),
		analyzer.HTTPStatusCodeFlag:     shared.Or(s.HTTPStatusCode, true),
		analyzer.TimeDateMonthFlag:      s.TimeDateMonth,
		analyzer.TimeWeekdayFlag:        s.TimeWeekday,
		analyzer.TimeMonthFlag:          s.TimeMonth,
		analyzer.TimeLayoutFlag:         s.TimeLayout,
		analyzer.CryptoHashFlag:         s.CryptoHash,
		analyzer.RPCDefaultPathFlag:     s.DefaultRPCPath,
		analyzer.SQLIsolationLevelFlag:  s.SQLIsolationLevel,
		analyzer.TLSSignatureSchemeFlag: s.TLSSignatureScheme,
		analyzer.ConstantKindFlag:       s.ConstantKind,
	} {
		if err := a.Flags.Set(name, strconv.FormatBool(on)); err != nil {
			return nil, err
		}
	}
	return a, nil
}
