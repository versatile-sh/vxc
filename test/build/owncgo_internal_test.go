package build

import "testing"

func TestTheArchivesOfGoAreNotHandedOutForAClosureWeCompile(t *testing.T) {
	for _, own := range []bool{false, true} {
		n := &schedNode{pkg: &Node{}, exported: true, done: make(chan struct{})}
		s := &schedBatch{ownCgo: own, nodes: map[string]*schedNode{"net": n}}
		s.exportOnce.Do(func() { s.exports = map[string]listed{"net": {ImportPath: "net", Export: "net.a"}} })
		s.settleExported(t.Context())
		if handed := n.out == "net.a"; handed == own {
			t.Errorf("we compile the closure: %v, go's archive handed out: %v", own, handed)
		}
	}
}
