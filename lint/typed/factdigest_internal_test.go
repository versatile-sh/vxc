package typed

import (
	"bytes"
	"encoding/gob"
	"go/types"
	"os"
	"os/exec"
	"reflect"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/kit/cache"
)

type digestFact struct {
	Names  []string
	Counts map[string]int
}

func (*digestFact) AFact() {}

type earlierFact struct{ N int }

const digestChild = "VXC_TEST_FACT_DIGEST"

func TestFactDigestDoesNotDependOnTheProcess(t *testing.T) {
	pkg := types.NewPackage("p", "p")
	fact := &digestFact{Names: []string{"x"}, Counts: map[string]int{"p": 1, "q": 2, "r": 3}}
	if mode := os.Getenv(digestChild); mode != "" {
		if mode == "late" {
			if err := gob.NewEncoder(new(bytes.Buffer)).Encode(earlierFact{1}); err != nil {
				t.Fatal(err)
			}
		}
		var b bytes.Buffer
		if err := gob.NewEncoder(&b).Encode(&digestFact{Names: []string{"x"}}); err != nil {
			t.Fatal(err)
		}
		store := newFactStore(nil, nil)
		store.pkgs[pkgFact{a: &analysis.Analyzer{Name: "a"}, typ: reflect.TypeFor[*digestFact]()}] = fact
		set, err := store.encode()
		if err != nil {
			t.Fatal(err)
		}
		n := &node{g: &graph{opts: Options{Levers: AllLevers()}}, pkg: &Package{ID: "p"}, records: set}
		d := n.outHash(pkg)
		if err := os.WriteFile(os.Getenv(digestChild+"_OUT"), append(d[:], b.Bytes()...), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	run := func(mode string) []byte {
		out := t.TempDir() + "/out"
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestFactDigestDoesNotDependOnTheProcess$")
		cmd.Env = append(os.Environ(), digestChild+"="+mode, digestChild+"_OUT="+out)
		if msg, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, msg)
		}
		raw, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	early, late := run("early"), run("late")
	if !bytes.Equal(early[:32], late[:32]) {
		t.Error("the output of a package with equal facts differs between processes")
	}
	if bytes.Equal(early[32:], late[32:]) {
		t.Error("the gob streams are equal, so this test no longer reproduces the type numbering it guards against")
	}
}

func TestFactDigestSeesEveryValue(t *testing.T) {
	of := func(f *digestFact) [32]byte {
		d, ok := digestFacts([]exported{{factHead{Analyzer: "a"}, f}})
		if !ok {
			t.Fatal("no digest")
		}
		return d
	}
	seen := map[[32]byte]int{}
	for i, f := range []*digestFact{
		{}, {Counts: map[string]int{}}, {Names: []string{"a"}}, {Names: []string{"b"}}, {Names: []string{"a", "b"}}, {Names: []string{"ab"}},
		{Counts: map[string]int{"a": 1}}, {Counts: map[string]int{"a": 2}}, {Counts: map[string]int{"b": 1}},
	} {
		if j, dup := seen[of(f)]; dup {
			t.Errorf("facts %d and %d share a digest", i, j)
		}
		seen[of(f)] = i
	}
}

func TestFactDigestOrdersEqualKeysByValue(t *testing.T) {
	f := &pointerFact{M: map[*int]string{new(int): "a", new(int): "b"}}
	first, _ := appendFact(nil, f)
	for range 64 {
		if again, _ := appendFact(nil, f); !bytes.Equal(again, first) {
			t.Fatal("the digest follows the order of the map")
		}
	}
}

type pointerFact struct{ M map[*int]string }

func (*pointerFact) AFact() {}

func TestTheOutputOfAPackageFollowsTheDigestOfItsFacts(t *testing.T) {
	pkg := types.NewPackage("p", "p")
	of := func(stream string, digest byte) cache.Key {
		n := &node{g: &graph{opts: Options{Levers: AllLevers()}}, pkg: &Package{ID: "p"}}
		n.records = factSet{Heads: []factHead{{Analyzer: "a"}}, Stream: []byte(stream), digest: cache.Key{digest}}
		return n.outHash(pkg)
	}
	if of("numbered 1", 1) != of("numbered 2", 1) {
		t.Error("two encodings of the same facts give two outputs")
	}
	if of("same", 1) == of("same", 2) {
		t.Error("two facts give one output")
	}
}
