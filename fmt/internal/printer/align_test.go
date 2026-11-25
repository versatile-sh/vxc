package printer

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/internal/align"
	"github.com/versatile-sh/vxc/fmt/internal/align/aligntest"
	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func TestAlignerCorpus(t *testing.T) {
	root := os.Getenv("VX_PRINT_CORPUS")
	if testing.Short() || root == "" {
		t.Skip("set VX_PRINT_CORPUS to a directory of Go files")
	}
	vp := &syntax.Parser{Bodies: syntax.All}
	var pr Printer
	var a align.Aligner
	files := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, ok := parsed(vp, src)
		if !ok {
			return nil
		}
		raw, ok := rawOutput(&pr, f)
		if !ok {
			return nil
		}
		files++
		want := aligntest.Reference(raw)
		if got := a.Append(nil, raw); !bytes.Equal(got, want) {
			t.Fatalf("%s: aligner differs from tabwriter+trimmer", path)
		}
		if got := a.Matches(raw, src); got != bytes.Equal(want, src) {
			t.Fatalf("%s: Matches=%v, tabwriter output equal to source=%v", path, got, !got)
		}
		for i, m := range mutants(src, files) {
			mf, ok := parsed(vp, m)
			if !ok {
				continue
			}
			mraw, ok := rawOutput(&pr, mf)
			if !ok {
				continue
			}
			mraw = bytes.Clone(mraw)
			if got, want := a.Matches(mraw, m), bytes.Equal(aligntest.Reference(mraw), m); got != want {
				t.Fatalf("%s mutant %d: Matches=%v, tabwriter verdict=%v", path, i, got, want)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("files=%d", files)
}

func parsed(vp *syntax.Parser, src []byte) (*vx.File, bool) {
	f, err := vp.Parse(src)
	return f, err == nil && f != nil && !f.Aborted
}

func mutants(src []byte, seed int) [][]byte {
	var out [][]byte
	edit := func(at int, del int, ins string) {
		if at < 0 || at+del > len(src) {
			return
		}
		m := append(append(bytes.Clone(src[:at]), ins...), src[at+del:]...)
		out = append(out, m)
	}
	nth := func(b byte, k int) int {
		n := 0
		for i, c := range src {
			if c == b {
				if n == k {
					return i
				}
				n++
			}
		}
		return -1
	}
	k := seed % 97
	edit(nth(' ', k), 1, "")
	edit(nth(' ', k), 0, " ")
	edit(nth('\t', k), 1, "        ")
	edit(nth('\t', k), 0, "\t")
	edit(nth('\n', k), 0, " ")
	edit(nth('\n', k), 0, "\n")
	edit(nth('\n', k), 1, " ")
	edit(nth('=', k), 0, "  ")
	edit(nth('/', k), 0, " ")
	edit(nth('}', k), 0, "\n")
	return out
}

func rawOutput(pr *Printer, f *vx.File) (out []byte, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	if f.Aborted {
		return nil, false
	}
	pr.src.reset(f)
	p := newPrinter(0, &pr.src)
	p.comments = pr.src.groups
	p.printNode(1)
	p.finish()
	return p.output, true
}
