package app

import "github.com/versatile-sh/vxc/kit/load"

func closureSizes(pkgs []*load.Package) map[*load.Package]int {
	out := map[*load.Package]int{}
	for _, p := range pkgs {
		seen := map[*load.Package]bool{}
		var walk func(q *load.Package)
		walk = func(q *load.Package) {
			if seen[q] {
				return
			}
			seen[q] = true
			for _, d := range q.Imported {
				walk(d)
			}
		}
		walk(p)
		out[p] = len(seen)
	}
	return out
}
