package build

import "context"

// Await returns once the packages that the test binary of importPath imports are compiled, or ctx ends.
func (b *Batch) Await(ctx context.Context, importPath string) {
	if b == nil || b.sched == nil {
		return
	}
	for _, id := range append(testedImports(b.sched.graph, importPath), "os", "reflect", "testing", "testing/internal/testdeps") {
		n := b.sched.nodes[id]
		if n == nil {
			continue
		}
		select {
		case <-n.done:
		case <-ctx.Done():
			return
		}
	}
}
