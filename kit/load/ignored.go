package load

import (
	"path/filepath"
	"slices"
)

// IgnoredFiles returns the absolute paths of the .go files in dir that the build of cfg excludes, as go/build decides:
// go list's IgnoredGoFiles. Excluded non-Go files (.s, .c) are not listed, as golangci-lint does not pass them.
func IgnoredFiles(cfg Config, dir string) []string {
	ctx := buildContext(cfg)
	bp, _ := ctx.ImportDir(dir, 0)
	if bp == nil {
		return nil
	}
	out := make([]string, 0, len(bp.IgnoredGoFiles))
	for _, f := range bp.IgnoredGoFiles {
		out = append(out, filepath.Join(dir, f))
	}
	slices.Sort(out)
	return out
}
