package selection

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func readersScan(inputs map[string][]string, file string) []string {
	var out []string
	for p, pkgs := range inputs {
		if file == p || strings.HasPrefix(file, p+string(filepath.Separator)) {
			out = append(out, pkgs...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func readersData() (map[string][]string, []string) {
	in := map[string][]string{}
	for i := range 3000 {
		for j := range 8 {
			in[fmt.Sprintf("/repo/pkg%04d/testdata/f%d.json", i, j)] = []string{fmt.Sprintf("ex.com/pkg%04d", i)}
		}
		in[fmt.Sprintf("/repo/pkg%04d/testdata", i)] = []string{fmt.Sprintf("ex.com/dir%04d", i), "ex.com/shared"}
	}
	in["/repo"] = []string{"ex.com/root"}
	in["/repo/pkg0001"] = []string{"ex.com/pkg0001"}
	var ch []string
	for i := range 300 {
		ch = append(ch, fmt.Sprintf("/repo/pkg%04d/x%d.go", i*7%3000, i), fmt.Sprintf("/repo/pkg%04d/testdata/f%d.json", i*7%3000, i%9), fmt.Sprintf("/repo/pkg%04d/testdata/sub/deep.txt", i))
	}
	return in, append(ch, "/repo", "/", "/x", "rel/path", "rel", ".")
}

func TestReadersMatchScan(t *testing.T) {
	in, ch := readersData()
	for _, f := range ch {
		if got, want := readers(in, f), readersScan(in, f); !slices.Equal(got, want) {
			t.Fatalf("%s: got %q, want %q", f, got, want)
		}
	}
}

func BenchmarkReaders(b *testing.B) {
	in, ch := readersData()
	b.ResetTimer()
	for range b.N {
		for _, f := range ch {
			_ = readers(in, f)
		}
	}
}

func BenchmarkReadersScan(b *testing.B) {
	in, ch := readersData()
	b.ResetTimer()
	for range b.N {
		for _, f := range ch[:300] {
			_ = readersScan(in, f)
		}
	}
}
