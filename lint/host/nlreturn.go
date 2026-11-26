package host

import (
	"strconv"

	"github.com/ssgreg/nlreturn/v2/pkg/nlreturn"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func nlreturnLinter(s typedapi.NlreturnSettings) *analysis.Analyzer {
	a := nlreturn.NewAnalyzer()
	if err := a.Flags.Set("block-size", strconv.Itoa(int(s.BlockSize))); err != nil {
		panic(err)
	}
	return a
}
