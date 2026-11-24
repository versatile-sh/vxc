package format

import (
	"bytes"
	"cmp"
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/gomod"
	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

var corpusNoise = []func([]byte) []byte{
	func(b []byte) []byte { return bytes.Replace(b, []byte("{\n"), []byte("{\n\n"), 1) },
	func(b []byte) []byte { return bytes.Replace(b, []byte("\n}\n"), []byte("\n\n}\n"), 1) },
	func(b []byte) []byte { return bytes.Replace(b, []byte("// "), []byte("//"), 1) },
	func(b []byte) []byte { return bytes.Replace(b, []byte(" := "), []byte(" :=\n"), 1) },
	func(b []byte) []byte { return bytes.Replace(b, []byte("\n\nfunc "), []byte("\nfunc "), 1) },
	func(b []byte) []byte {
		return bytes.Replace(b, []byte("\tif err != nil {"), []byte("\n\tif err != nil {"), 1)
	},
	func(b []byte) []byte { return bytes.Replace(b, []byte("{\n\t\t"), []byte("{"), 1) },
	func(b []byte) []byte { return bytes.Replace(b, []byte("\n\t\""), []byte("\n\n\t\""), 1) },
}

func TestFumptCleanCorpus(t *testing.T) {
	root := os.Getenv("VX_CHECK_CORPUS")
	if testing.Short() || root == "" {
		t.Skip("set VX_CHECK_CORPUS to a directory of Go files")
	}
	proj, err := gomod.Load(gomod.Env{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	o := gofumpt.Options{LangVersion: "go1.24", ModulePath: "example.com/m"}
	exact := &Pipeline{GoFumpt: &GoFumpt{LangVersion: o.LangVersion, ModulePath: o.ModulePath, IgnoreGoMod: true}, Project: proj, Exact: true}
	same := func(src []byte) bool {
		res, err := exact.File(context.Background(), "a.go", src, true, false)
		return err == nil && bytes.Equal(res.Out, src)
	}
	var c Checker
	var files, clean, proved, dirty, provedDirty, noised int
	missed := map[string]int{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files++
		v := c.Fumpt(src, o, true, false)
		ok := v == VerdictClean
		real := same(src)
		if v != VerdictUnknown && ok != real {
			t.Errorf("%s: verdict %d but gofumpt leaves it unchanged: %v", path, v, real)
		}
		if ok {
			proved++
		}
		if !real {
			dirty++
			if v == VerdictDirty {
				provedDirty++
			}
		}
		if real {
			clean++
			if !ok {
				missed[c.missReason(src, o)]++
			}
			for _, noise := range corpusNoise {
				n := noise(src)
				if bytes.Equal(n, src) {
					continue
				}
				noised++
				if v := c.Fumpt(n, o, true, false); v != VerdictUnknown && (v == VerdictClean) != same(n) {
					t.Errorf("%s: a noised copy has verdict %d but gofumpt disagrees", path, v)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("files=%d gofumpt-clean=%d proved=%d dirty=%d proved-dirty=%d noised=%d", files, clean, proved, dirty, provedDirty, noised)
	reasons := slices.SortedFunc(maps.Keys(missed), func(a, b string) int { return cmp.Compare(missed[b], missed[a]) })
	for _, r := range reasons {
		t.Logf("clean but unproved: %5d %s", missed[r], r)
	}
}

func (c *Checker) missReason(src []byte, o gofumpt.Options) string {
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	switch {
	case err != nil || f == nil:
		return "parse"
	case !importsSorted(f):
		return "imports"
	case simplifiable(f):
		return "simplify"
	}
	r := fumptCheck{f: f, octal: true, modulePrefix: modulePrefix(o.ModulePath)}
	decls := f.Root(1).Decls()
	for i := 1; i < len(decls); i++ {
		if r.joins(decls[i-1], decls[i]) {
			return "file: joins"
		}
	}
	if r.unseparated(decls) {
		return "file: unseparated"
	}
	if r.commentsFire() {
		return "file: comments"
	}
	for id, k := range f.Kind {
		if int(k) < len(fumptRules) && fumptRules[k] != nil && fumptRules[k](&r, vx.NodeID(id)) {
			return "rule: " + k.String()
		}
	}
	if r.unsure {
		return "unsure"
	}
	return "print"
}
