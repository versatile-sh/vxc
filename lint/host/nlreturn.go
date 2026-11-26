package host

import (
	"strconv"
	"sync"

	"github.com/ssgreg/nlreturn/v2/pkg/nlreturn"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var nlreturnRun sync.Mutex

func nlreturnLinter(s typedapi.NlreturnSettings) *analysis.Analyzer {
	a := nlreturn.NewAnalyzer()
	size := strconv.Itoa(int(s.BlockSize))
	run := a.Run
	a.Run = func(pass *analysis.Pass) (any, error) {
		nlreturnRun.Lock()
		defer nlreturnRun.Unlock()
		if err := a.Flags.Set("block-size", size); err != nil {
			return nil, err
		}
		return run(pass)
	}
	return a
}
