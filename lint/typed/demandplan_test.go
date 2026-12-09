package typed

import (
	"crypto/sha256"
	"maps"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

type countingStore struct {
	cache.Store
	gets, puts atomic.Int64
}

func (c *countingStore) Get(k cache.Key) ([]byte, bool, error) {
	c.gets.Add(1)
	return c.Store.Get(k)
}

func (c *countingStore) Put(k cache.Key, v []byte) error {
	c.puts.Add(1)
	return c.Store.Put(k, v)
}

func planGraph(t *testing.T, dir string, store cache.Store, rootSrc string) *graph {
	t.Helper()
	write := func(name, src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("dep.go", "package dep\n\nfunc Used() int { return helper() }\n\nfunc helper() int { return 1 }\n\nfunc Unused() int { return 2 }\n")
	write("root.go", rootSrc)
	g := &graph{ext: hosted, opts: Options{Store: store}}
	dep := &node{g: g, mode: modeFacts, pkg: &Package{ID: "dep", Dir: dir, GoFiles: []string{"dep.go"}, Standard: true}}
	root := &node{g: g, root: true, mode: modeFacts, pkg: &Package{ID: "root", Dir: dir, GoFiles: []string{"root.go"}, Sums: []cache.Key{sha256.Sum256([]byte(rootSrc))}}}
	g.nodes = []*node{dep, root}
	return g
}

func TestAWarmDemandPlanSkipsTheScansAndKeepsTheSameResult(t *testing.T) {
	dir := t.TempDir()
	store := &countingStore{Store: cache.NewMemory()}
	src := "package root\n\nfunc F() int { return dep.Used() }\n"
	cold := planGraph(t, dir, store, src)
	cold.planDemand(2)
	if cold.want == nil || !cold.want.set()["Used"] || !cold.want.set()["helper"] || cold.want.set()["Unused"] {
		t.Fatalf("cold want = %v", cold.want.set())
	}
	coldGets := store.gets.Load()
	store.gets.Store(0)
	warm := planGraph(t, dir, store, src)
	warm.planDemand(2)
	if store.gets.Load() != 1 {
		t.Fatalf("warm plan did %d store reads, want 1 (cold did %d)", store.gets.Load(), coldGets)
	}
	if !maps.Equal(warm.want.set(), cold.want.set()) || warm.nodes[0].kept != cold.nodes[0].kept || warm.nodes[0].kept == (cache.Key{}) {
		t.Fatalf("warm plan differs from the cold one")
	}
	store.gets.Store(0)
	edited := planGraph(t, dir, store, "package root\n\nfunc F() int { return dep.Unused() }\n")
	edited.planDemand(2)
	if !edited.want.set()["Unused"] || edited.nodes[0].kept == cold.nodes[0].kept {
		t.Fatalf("an edited root reused the old plan: want = %v", edited.want.set())
	}
}

func TestADemandPlanRoundTripsAndRejectsATruncatedEntry(t *testing.T) {
	g := planGraph(t, t.TempDir(), cache.NewMemory(), "package root\n\nfunc F() int { return dep.Used() }\n")
	g.planDemand(1)
	raw, err := encodePlan(g.want, g.nodes)
	if err != nil {
		t.Fatal(err)
	}
	want, kept, ok := decodePlan(raw, g.nodes)
	if !ok || !maps.Equal(want.set(), g.want.set()) || kept[0] != g.nodes[0].kept {
		t.Fatalf("round trip lost data: ok=%v", ok)
	}
	for _, cut := range []int{0, 10, len(raw) - 1} {
		if _, _, ok := decodePlan(raw[:cut], g.nodes); ok {
			t.Errorf("an entry cut to %d of %d bytes decoded", cut, len(raw))
		}
	}
}
