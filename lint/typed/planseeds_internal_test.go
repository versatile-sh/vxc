package typed

import (
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

func TestAnEditThatNamesNoNewDeclarationKeepsTheDemandPlan(t *testing.T) {
	const src = "package root\n\nfunc F() int { return dep.Used() }\n"
	for _, tc := range []struct {
		name, src string
		reused    bool
	}{
		{name: "comment", src: src + "\n// more\n", reused: true},
		{name: "new private function", src: src + "\nfunc brandNew(n int) int { return n }\n", reused: true},
		{name: "names a dependency function", src: src + "\nfunc G() int { return dep.Unused() }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			store := &countingStore{Store: cache.NewMemory()}
			planGraph(t, dir, store, src).planDemand(2)
			store.puts.Store(0)
			got := planGraph(t, dir, store, tc.src)
			got.planDemand(2)
			reused := store.puts.Load() == 1
			if reused != tc.reused {
				t.Fatalf("reused = %v, want %v (%d writes)", reused, tc.reused, store.puts.Load())
			}
			fresh := planGraph(t, dir, cache.NewMemory(), tc.src)
			fresh.planDemand(2)
			if got.nodes[0].kept != fresh.nodes[0].kept {
				t.Fatal("the reused plan keeps other bodies than a fresh one")
			}
			for _, name := range []string{"Used", "helper", "Unused"} {
				if got.want.set()[name] != fresh.want.set()[name] {
					t.Errorf("%s: reused %v, fresh %v", name, got.want.set()[name], fresh.want.set()[name])
				}
			}
		})
	}
}
