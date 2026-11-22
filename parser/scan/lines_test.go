package scan

import (
	"bytes"
	"go/token"
	"math/rand/v2"
	"slices"
	"testing"
)

func linesIndexByte(dst []uint32, src []byte) []uint32 {
	dst = append(dst[:0], 0)
	for off := 0; ; {
		i := bytes.IndexByte(src[off:], '\n')
		if i < 0 {
			return dst
		}
		off += i + 1
		if off >= len(src) {
			return dst
		}
		dst = append(dst, uint32(off))
	}
}

func linesStd(src []byte) []uint32 {
	f := token.NewFileSet().AddFile("", -1, len(src))
	f.SetLinesForContent(src)
	var out []uint32
	for _, l := range f.Lines() {
		out = append(out, uint32(l))
	}
	return out
}

func randomSource(r *rand.Rand, n int) []byte {
	alphabet := []byte("a \t\n\x00\xff\"\\/*`'\r_9")
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.IntN(len(alphabet))]
	}
	return b
}

func checkLines(t *testing.T, src []byte) {
	t.Helper()
	for off := range min(len(src)+1, 3) {
		got := Lines(nil, src[off:])
		if want := linesIndexByte(nil, src[off:]); !slices.Equal(got, want) {
			t.Fatalf("Lines(%q) = %v, IndexByte loop %v", src[off:], got, want)
		}
		if want := linesStd(src[off:]); len(src) > off && !slices.Equal(got, want) {
			t.Fatalf("Lines(%q) = %v, go/token %v", src[off:], got, want)
		}
	}
}

func TestLinesMatchGoToken(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for n := range 300 {
		checkLines(t, randomSource(r, n))
	}
	checkLines(t, randomSource(r, 64*64*3+17))
	for _, s := range []string{"", "\n", "\n\n", "a\n", "\na", "package p\n"} {
		checkLines(t, []byte(s))
	}
}

func FuzzLines(f *testing.F) {
	f.Add([]byte("package p\n\nfunc f() {}\n"))
	f.Fuzz(func(t *testing.T, src []byte) { checkLines(t, src) })
}

func BenchmarkLines(b *testing.B) {
	srcs, size := benchSources(b)
	impls := map[string]func([]uint32, []byte) []uint32{"IndexByte": linesIndexByte, "Kernel": Lines}
	for name, f := range impls {
		b.Run(name, func(b *testing.B) {
			var dst []uint32
			b.SetBytes(int64(size))
			for b.Loop() {
				for _, src := range srcs {
					dst = f(dst, src)
				}
			}
		})
	}
}
