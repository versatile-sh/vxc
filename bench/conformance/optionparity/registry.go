package optionparity

import (
	"slices"

	"github.com/versatile-sh/vxc/lint/typed/full"
	"github.com/versatile-sh/vxc/lint/typed/native"
)

// GroupExceptions are the linters some of whose analyzers run vxc's own code by default but whose settings the option
// gate does not hold, each with why.
var GroupExceptions = map[string]string{
	"staticcheck": "160 of its checks run on vxc's ports, with initialisms and the whitelists read by typed; its 416 points (every check of checks[], the 63 HTTP status codes) have no fixtures yet: #1437",
	"govet":       "a group of go vet passes, hosted as a whole: each pass takes its settings as its own go vet flags under govet.settings, which typed hands to the hosted and the ported pass alike, so a setting cannot reach one and miss the other",
}

// Ported names the linters of typed's runtime native selection (native.Linters, native.Checks, native.Owned, less
// native.AwaitingFlip) by the golangci-lint linter each belongs to, GroupExceptions left out.
func Ported() map[string]bool {
	out := map[string]bool{}
	for name, a := range full.Registry {
		if a.Native == nil || slices.Contains(native.AwaitingFlip, name) {
			continue
		}
		out[linterOf(name)] = true
	}
	for _, l := range native.Owned {
		out[linterOf(l.Analyzer.Name)] = true
	}
	for name := range GroupExceptions {
		delete(out, name)
	}
	return out
}

func linterOf(analyzer string) string {
	if l := full.Registry[analyzer].Linter; l != "" {
		return l
	}
	return analyzer
}
