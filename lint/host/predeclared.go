package host

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nishanths/predeclared/passes/predeclared"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

var predeclaredFlags = &globalFlags{upstream: predeclared.Analyzer}

func predeclaredLinter(s typedapi.PredeclaredSettings) *analysis.Analyzer {
	return predeclaredFlags.with(map[string]string{
		"ignore":   strings.Join(s.Ignore, ","),
		"q":        strconv.FormatBool(s.QualifiedName),
		"mode":     predeclaredMode(s.Mode),
		"pkglevel": "false",
	})
}

func predeclaredMode(modes []string) string {
	var b strings.Builder
	for _, m := range modes {
		switch m {
		case "declare":
			b.WriteByte('d')
		case "shadow":
			b.WriteByte('s')
		default:
			fmt.Fprintf(shared.Warnings, "predeclared: unsupported mode %q\n", m)
			b.WriteByte('s')
		}
	}
	if b.Len() == 0 {
		return "s"
	}
	return b.String()
}
