package typed

import (
	"bytes"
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

func TestADamagedNamesEntryIsNotTrusted(t *testing.T) {
	const src = "package root\n\nfunc F() int { return dep.Used() }\n"
	dir := t.TempDir()
	store := cache.NewMemory()
	planGraph(t, dir, store, src).planDemand(2)
	g := planGraph(t, dir, store, src)
	p, ok := g.seedPlan()
	if !ok || p.names == nil || !p.names.has("Unused") {
		t.Fatal("the first run did not save the names")
	}
	k := part(p.declared, "names")
	raw, _, err := store.Get(k)
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.Clone(raw)
	clear(raw[len(raw)-declaredBits/8:])
	if err := store.Put(k, raw); err != nil {
		t.Fatal(err)
	}
	if p, _ := g.seedPlan(); p.names != nil {
		t.Fatal("a names entry with cleared bits is still used")
	}
}
