package host

import (
	"strconv"

	"github.com/breml/errchkjson"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func errchkjsonLinter(s typedapi.ErrchkjsonSettings) (*analysis.Analyzer, error) {
	a := errchkjson.NewAnalyzer()
	for name, on := range map[string]bool{"omit-safe": !s.CheckErrorFreeEncoding, "report-no-exported": s.ReportNoExported} {
		if err := a.Flags.Set(name, strconv.FormatBool(on)); err != nil {
			return nil, err
		}
	}
	return a, nil
}
