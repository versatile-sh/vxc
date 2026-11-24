package cache

import (
	"encoding/binary"
	"math/rand/v2"
	"testing"
	"time"
)

func referenceSumOf(parts ...[]byte) Hash {
	var buf []byte
	for _, p := range parts {
		buf = binary.AppendUvarint(buf, uint64(len(p)))
		buf = append(buf, p...)
	}
	return Sum(buf)
}

func randomPart(r *rand.Rand, max int) []byte {
	b := make([]byte, r.IntN(max))
	for i := range b {
		b[i] = byte(r.IntN(256))
	}
	return b
}

func TestSumOfEqualsTheReference(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		parts := make([][]byte, r.IntN(6))
		for i := range parts {
			parts[i] = randomPart(r, 400)
		}
		if got, want := SumOf(parts...), referenceSumOf(parts...); got != want {
			t.Fatalf("SumOf differs from the reference for %d parts", len(parts))
		}
	}
}

func TestGetKeyEqualsTheReference(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 500 {
		run := &Run{store: openTemp(t), Salt: Sum(randomPart(r, 40)), old: map[string]record{}, next: map[string]record{}}
		ctx := randomPart(r, 300)
		run.Context = func(string) []byte { return ctx }
		p := Probe{path: string(randomPart(r, 300)), sum: Sum(randomPart(r, 40)), Known: true}
		run.Get(&p)
		if want := referenceSumOf(run.Salt[:], []byte(p.path), p.sum[:], ctx); p.key != want {
			t.Fatal("Get key differs from the reference")
		}
	}
}

func openTemp(tb testing.TB) *Files {
	tb.Helper()
	s, err := Open(tb.TempDir(), time.Now)
	if err != nil {
		tb.Fatal(err)
	}
	return s
}

func BenchmarkGetKey(b *testing.B) {
	run := &Run{store: openTemp(b), Salt: Sum([]byte("salt")), old: map[string]record{}, next: map[string]record{}}
	run.Context = func(string) []byte { return []byte("ctx-ctx-ctx") }
	p := Probe{path: "/home/user/work/kubernetes/staging/src/k8s.io/api/core/v1/types.go", sum: Sum([]byte("x")), Known: true}
	run.Get(&p)
	run.old[p.path] = record{key: p.key, hasVal: true}
	b.ReportAllocs()
	for b.Loop() {
		run.Get(&p)
	}
}
