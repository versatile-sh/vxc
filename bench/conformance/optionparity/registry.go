package optionparity

import (
	"slices"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/native"
)

// Ported lists the linters whose analyzers run natively by default.
func Ported() map[string]bool {
	out := map[string]bool{}
	for name, a := range typed.Registry {
		if a.Native == nil || slices.Contains(native.AwaitingFlip, name) {
			continue
		}
		out[linterOf(name)] = true
	}
	for _, l := range native.Owned {
		out[linterOf(l.Analyzer.Name)] = true
	}
	return out
}

func linterOf(analyzer string) string {
	if l := typed.Registry[analyzer].Linter; l != "" {
		return l
	}
	return analyzer
}
