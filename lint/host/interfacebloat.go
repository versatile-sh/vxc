package host

import (
	interfacebloat "github.com/sashamelentyev/interfacebloat/pkg/analyzer"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func interfacebloatLinter(s typedapi.InterfacebloatSettings) (*analysis.Analyzer, error) {
	a := interfacebloat.New()
	if err := a.Flags.Set(interfacebloat.InterfaceMaxMethodsFlag, itoa(limitOr(s.Max, 10))); err != nil {
		return nil, err
	}
	return a, nil
}
