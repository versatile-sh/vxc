package host

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/blizzy78/varnamelen"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func varnamelenLinter(s typedapi.VarnamelenSettings) (a *analysis.Analyzer, err error) {
	defer func() {
		if r := recover(); r != nil {
			a, err = nil, fmt.Errorf("ignore-decls: %v", r)
		}
	}()
	a = varnamelen.NewAnalyzer()
	flags := map[string]string{
		"checkReceiver":      strconv.FormatBool(s.CheckReceiver),
		"checkReturn":        strconv.FormatBool(s.CheckReturn),
		"checkTypeParam":     strconv.FormatBool(s.CheckTypeParam),
		"ignoreTypeAssertOk": strconv.FormatBool(s.IgnoreTypeAssertOk),
		"ignoreMapIndexOk":   strconv.FormatBool(s.IgnoreMapIndexOk),
		"ignoreChanRecvOk":   strconv.FormatBool(s.IgnoreChanRecvOk),
		"ignoreNames":        strings.Join(s.IgnoreNames, ","),
		"ignoreDecls":        strings.Join(s.IgnoreDecls, ","),
	}
	if s.MaxDistance > 0 {
		flags["maxDistance"] = strconv.Itoa(s.MaxDistance)
	}
	if s.MinNameLength > 0 {
		flags["minNameLength"] = strconv.Itoa(s.MinNameLength)
	}
	for k, v := range flags {
		if err := a.Flags.Set(k, v); err != nil {
			return nil, err
		}
	}
	return a, nil
}
