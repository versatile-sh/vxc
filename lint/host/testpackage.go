package host

import (
	"strings"

	"github.com/maratori/testpackage/pkg/testpackage"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func testpackageLinter(s typedapi.TestpackageSettings) (*analysis.Analyzer, error) {
	a := testpackage.NewAnalyzer()
	if s.SkipRegexp != nil {
		if err := a.Flags.Set(testpackage.SkipRegexpFlagName, *s.SkipRegexp); err != nil {
			return nil, err
		}
	}
	if len(s.AllowPackages) > 0 {
		if err := a.Flags.Set(testpackage.AllowPackagesFlagName, strings.Join(s.AllowPackages, ",")); err != nil {
			return nil, err
		}
	}
	return a, nil
}
