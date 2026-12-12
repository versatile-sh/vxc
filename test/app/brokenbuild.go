package app

import (
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
)

type brokenBuild struct {
	compile map[string]string
	tests   map[string]bool
}

func parseBrokenBuild(stderr string) brokenBuild {
	b := brokenBuild{compile: map[string]string{}, tests: map[string]bool{}}
	for line := range strings.Lines(stderr) {
		head, ok := strings.CutPrefix(line, "# ")
		if !ok {
			continue
		}
		fields := strings.Fields(head)
		switch len(fields) {
		case 1:
			b.compile[fields[0]] = ""
		case 2:
			b.tests[strings.TrimSuffix(fields[0], "_test")] = true
		}
	}
	return b
}

func (b brokenBuild) breaks(p *load.Package) bool {
	if b.tests[p.ImportPath] {
		return true
	}
	return len(b.compile) > 0 && brokenDependency(p, b.compile) != nil
}
