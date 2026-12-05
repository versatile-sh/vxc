package gomod

import (
	_ "embed"
	"strings"
)

//go:embed golangci-std.txt
var golangciStd string

// GolangciStdPackages lists the import paths gci counts as standard inside golangci-lint 2.15.0: the table that release
// embeds, generated from go1.27.0, whatever the toolchain at hand holds.
func GolangciStdPackages() map[string]bool {
	std := map[string]bool{}
	for p := range strings.SplitSeq(strings.TrimSpace(golangciStd), "\n") {
		std[p] = true
	}
	return std
}
