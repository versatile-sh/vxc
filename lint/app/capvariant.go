package app

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
)

func packageVariants() port.PackageVariant {
	external := map[string]bool{}
	internal := map[string]bool{}
	scanned := map[string]bool{}
	return func(file string) int {
		dir := filepath.Dir(file)
		if !scanned[dir] {
			scanned[dir] = true
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				name := e.Name()
				if e.IsDir() || !strings.HasSuffix(name, "_test.go") {
					continue
				}
				path := filepath.Join(dir, name)
				f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly)
				switch {
				case err != nil:
				case strings.HasSuffix(f.Name.Name, "_test"):
					external[path] = true
				default:
					internal[dir] = true
				}
			}
		}
		switch {
		case external[filepath.Join(dir, filepath.Base(file))]:
			return 2
		case internal[dir]:
			return 1
		}
		return 0
	}
}
