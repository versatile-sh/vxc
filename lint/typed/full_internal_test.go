package typed

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/full"
)

var (
	hosted     = *full.Registry["printf"].Ext
	irBuilders = hosted.IRBuilders
	irFactOnly = hosted.IRFactOnly
)

func testBuildsIR(a *analysis.Analyzer) bool { return (&graph{ext: hosted}).buildsIR(a) }
