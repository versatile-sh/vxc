package scan

import (
	"math/rand/v2"
	"testing"
)

var indexStopVariants = map[string]func([]byte, byte, byte, byte) int{"SWAR": indexStopSWAR, "Kernel": indexStop}

var stopSets = [][3]byte{{'\n', '\n', '\n'}, {'"', '\\', '\n'}, {'`', '`', '`'}, {'*', '\n', '*'}}

func checkStop(t *testing.T, src []byte) {
	t.Helper()
	for _, s := range stopSets {
		for off := range min(len(src)+1, 40) {
			want := indexStopLoop(src[off:], s[0], s[1], s[2])
			for name, f := range indexStopVariants {
				if got := f(src[off:], s[0], s[1], s[2]); got != want {
					t.Fatalf("%s(%q, %q) = %d, want %d", name, src[off:], s, got, want)
				}
			}
		}
	}
}

func TestIndexStop(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for n := range 200 {
		src := make([]byte, n)
		for i := range src {
			src[i] = 'a' + byte(r.IntN(26))
		}
		checkStop(t, src)
		if n > 0 {
			for _, c := range []byte{'\n', '"', '\\', '`', '*', 0, 0x80, 0xff, 0x7f} {
				src[r.IntN(n)] = c
				checkStop(t, src)
			}
		}
	}
}

func FuzzIndexStop(f *testing.F) {
	f.Add([]byte("// a comment\n"))
	f.Fuzz(func(t *testing.T, src []byte) { checkStop(t, src) })
}

type stopCase struct {
	src []byte
	set [3]byte
}

func stopCases(b *testing.B) []stopCase {
	b.Helper()
	srcs, _ := benchSources(b)
	var s Scanner
	var cases []stopCase
	for _, src := range srcs {
		_ = s.Scan(src)
		for i, k := range s.Kinds() {
			t := s.Text(i)
			switch {
			case k == Comment && t[1] == '/':
				cases = append(cases, stopCase{src[s.off[i]+2:], [3]byte{'\n', '\n', '\n'}})
			case k == Comment:
				cases = append(cases, stopCase{src[s.off[i]+2:], [3]byte{'*', '\n', '*'}})
			case k == String && t[0] == '"':
				cases = append(cases, stopCase{src[s.off[i]+1:], [3]byte{'"', '\\', '\n'}})
			case k == String:
				cases = append(cases, stopCase{src[s.off[i]+1:], [3]byte{'`', '`', '`'}})
			}
		}
	}
	return cases
}

func BenchmarkIndexStop(b *testing.B) {
	cases := stopCases(b)
	variants := map[string]func([]byte, byte, byte, byte) int{"Loop": indexStopLoop}
	for k, v := range indexStopVariants {
		variants[k] = v
	}
	for name, f := range variants {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				for _, c := range cases {
					f(c.src, c.set[0], c.set[1], c.set[2])
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(len(cases)), "ns/call")
		})
	}
}
