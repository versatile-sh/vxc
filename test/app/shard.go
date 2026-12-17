package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/vxc/kit/load"
)

const untestedSize = 1 << 10

func testSizes(pkgs []*load.Package) map[string]int64 {
	sizes := make(map[string]int64, len(pkgs))
	for _, p := range pkgs {
		size := int64(untestedSize)
		for _, name := range slices.Concat(p.TestGoFiles, p.XTestGoFiles) {
			if src, err := os.ReadFile(filepath.Clean(filepath.Join(p.Dir, name))); err == nil {
				size += int64(len(src) - bytes.Count(src, []byte{'\r'}))
			}
		}
		sizes[p.ImportPath] = size
	}
	return sizes
}
