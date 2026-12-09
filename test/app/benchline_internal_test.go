package app

import (
	"bytes"
	"slices"
	"testing"
)

type writes struct{ got [][]byte }

func (w *writes) Write(b []byte) (int, error) {
	w.got = append(w.got, slices.Clone(b))
	return len(b), nil
}

func TestABenchmarkResultLineReachesTheConverterWhole(t *testing.T) {
	rows := []struct {
		name   string
		chunks []string
		want   []string
	}{
		{"split after the name", []string{"BenchmarkA\n", "BenchmarkA-4   \t", "       1\t       300.0 ns/op\n", "PASS\n"}, []string{"BenchmarkA\n", "BenchmarkA-4   \t       1\t       300.0 ns/op\n", "PASS\n"}},
		{"split inside the result", []string{"BenchmarkA-4   \t", "       1\t", "  300.0 ns/op\nPASS\n"}, []string{"BenchmarkA-4   \t       1\t  300.0 ns/op\nPASS\n"}},
		{"name ends a longer chunk", []string{"goos: linux\nBenchmarkLong/sub-8 \t", "2\t 5 ns/op\n"}, []string{"goos: linux\n", "BenchmarkLong/sub-8 \t2\t 5 ns/op\n"}},
		{"not a benchmark", []string{"Benchmarks\t", "x\n"}, []string{"Benchmarks\t", "x\n"}},
		{"plain partial line", []string{"--- FAIL: TestA", " (0.00s)\n"}, []string{"--- FAIL: TestA", " (0.00s)\n"}},
		{"held until the end", []string{"BenchmarkA-4 \t"}, []string{"BenchmarkA-4 \t"}},
	}
	for _, r := range rows {
		w := &writes{}
		tl := &tail{w: w}
		for _, c := range r.chunks {
			if n, err := tl.Write([]byte(c)); n != len(c) || err != nil {
				t.Fatalf("%s: wrote %d of %d: %v", r.name, n, len(c), err)
			}
		}
		tl.flush()
		if !slices.EqualFunc(w.got, r.want, func(a []byte, b string) bool { return bytes.Equal(a, []byte(b)) }) {
			t.Errorf("%s: got %q, want %q", r.name, w.got, r.want)
		}
		if tl.last != r.chunks[len(r.chunks)-1][len(r.chunks[len(r.chunks)-1])-1] {
			t.Errorf("%s: last byte %q", r.name, tl.last)
		}
	}
}
