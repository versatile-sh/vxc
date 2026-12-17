package build

import (
	"testing"
	"testing/synctest"
)

func TestAwaitReturnsOnceWhatTheTestBinaryImportsIsCompiled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := &Graph{nodes: map[string]*Node{}}
		s := &schedBatch{nodes: map[string]*schedNode{}, graph: g}
		for id, imports := range map[string][]string{"p": {"dep"}, "p [p.test]": {"dep", "helper"}, "dep": nil, "helper": nil, "other": nil} {
			g.nodes[id] = &Node{listed: listed{ImportPath: id, listedVet: listedVet{Imports: imports}}}
			s.nodes[id] = &schedNode{pkg: g.nodes[id], done: make(chan struct{})}
		}
		back := false
		go func() {
			(&Batch{sched: s}).Await(t.Context(), "p")
			back = true
		}()
		s.nodes["dep"].settle("dep.a", nil)
		synctest.Wait()
		if back {
			t.Fatal("Await returned before the import of a test file was compiled")
		}
		s.nodes["helper"].settle("helper.a", nil)
		synctest.Wait()
		if !back {
			t.Fatal("Await waits for a package that the test binary does not import")
		}
	})
}
