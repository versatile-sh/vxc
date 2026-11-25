package host

import (
	"strconv"
	"sync"

	"github.com/karamaru-alpha/copyloopvar"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

var (
	copyloopvarUpstream = copyloopvar.NewAnalyzer()
	copyloopvarMu       sync.RWMutex
	copyloopvarAlias    *bool
)

func copyloopvarLinter(s typedapi.CopyloopvarSettings) (*analysis.Analyzer, error) {
	a := *copyloopvarUpstream
	a.Run = func(pass *analysis.Pass) (any, error) { return copyloopvarRun(pass, s.CheckAlias) }
	return &a, nil
}

func copyloopvarRun(pass *analysis.Pass, alias bool) (any, error) {
	for {
		copyloopvarMu.RLock()
		if copyloopvarAlias != nil && *copyloopvarAlias == alias {
			defer copyloopvarMu.RUnlock()
			return copyloopvarUpstream.Run(pass)
		}
		copyloopvarMu.RUnlock()
		copyloopvarMu.Lock()
		if err := copyloopvarUpstream.Flags.Set("check-alias", strconv.FormatBool(alias)); err != nil {
			copyloopvarMu.Unlock()
			return nil, err
		}
		copyloopvarAlias = &alias
		copyloopvarMu.Unlock()
	}
}
