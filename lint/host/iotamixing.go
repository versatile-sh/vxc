package host

import (
	"flag"
	"strconv"
	"sync"

	iotamixing "github.com/AdminBenni/iota-mixing/pkg/analyzer"
	"github.com/AdminBenni/iota-mixing/pkg/analyzer/flags"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var (
	iotamixingMu      sync.RWMutex
	iotamixingApplied string
)

func iotamixingLinter(s typedapi.IotamixingSettings) *analysis.Analyzer {
	a := iotamixing.GetIotaMixingAnalyzer()
	run, want := a.Run, strconv.FormatBool(s.ReportIndividual)
	a.Run = func(pass *analysis.Pass) (any, error) {
		for {
			iotamixingMu.RLock()
			if iotamixingApplied == want {
				defer iotamixingMu.RUnlock()
				return run(pass)
			}
			iotamixingMu.RUnlock()
			iotamixingMu.Lock()
			var fs flag.FlagSet
			flags.SetupFlags(&fs)
			if err := fs.Set(flags.ReportIndividualFlagName, want); err != nil {
				iotamixingMu.Unlock()
				return nil, err
			}
			iotamixingApplied = want
			iotamixingMu.Unlock()
		}
	}
	return a
}
