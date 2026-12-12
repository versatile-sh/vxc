package safe_test

import (
	"testing"

	"github.com/versatile-sh/vxc/kit/safe"
)

func TestAGroupRaisesTheFirstPanicOfItsGoroutinesInTheWaiter(t *testing.T) {
	var g safe.Group
	g.Spawn(func() { panic("in a group") })
	g.Spawn(func() {})
	defer func() {
		p, ok := recover().(safe.Panic)
		if !ok || p.Value != "in a group" || p.Stack == "" {
			t.Fatalf("recovered %+v, want the group's panic with its stack", p)
		}
	}()
	g.Wait()
	t.Fatal("Wait returned after a goroutine panicked")
}
