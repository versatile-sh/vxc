package app

import "slices"

func importGraph(ld loaded) map[string][]string {
	graph := map[string][]string{}
	if ld.res == nil {
		return graph
	}
	for _, p := range ld.res.Packages {
		if p.ForTest != "" {
			continue
		}
		graph[p.ImportPath] = slices.Concat(p.Imports, p.TestImports, p.XTestImports)
	}
	return graph
}

// ImportChain returns the shortest chain of imports from one package to another, both included, or nil when there is none.
func ImportChain(graph map[string][]string, from, to string) []string {
	if from == to {
		return []string{from}
	}
	prev := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range graph[cur] {
			if _, seen := prev[next]; seen {
				continue
			}
			prev[next] = cur
			if next == to {
				var chain []string
				for at := to; at != ""; at = prev[at] {
					chain = append(chain, at)
				}
				slices.Reverse(chain)
				return chain
			}
			queue = append(queue, next)
		}
	}
	return nil
}
