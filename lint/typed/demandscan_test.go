package typed

import (
	"bytes"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const scanSample = `package sample

import (
	"fmt"
	alias "strings"
)

type (
	Box[T any] struct{ v T; next *Box[T] }
	Alias = map[string]Box[int]
	Iface interface {
		M(x int) (y fmt.Stringer)
		~int | ~string
	}
)

const (
	A, B = iota, iota * 2
	C
	D string = "d"
)

var x, y = f(), alias.ToUpper("y")

var _ = struct{}{}

var lit = func() int { return len(alias.Fields("a")) }()

func f() int { return len(alias.Fields("a b")) }

func (b *Box[T]) Get() T { return b.v }

func (b (*Box[T])) Set(v T) { b.v = v }

func (Box[T]) Zero() (z T) { return }

func Generic[K comparable, V any](m map[K]V) []K {
	var out []K
	for k := range m {
		out = append(out, k)
	}
	return out
}

type plain int

func (p plain) String() string { return fmt.Sprint(int(p)) }

func (*plain) Ptr() struct{ a int } { return struct{ a int }{} }

func asm(x int) int

func labels() {
outer:
	for {
		switch {
		case true:
			break outer
		default:
			goto outer
		}
	}
	func() { _ = A }()
}
`

func scanBoth(t *testing.T, dir string, files []string, std bool) (ref, fast []byte, refOK, fastOK bool) {
	t.Helper()
	n := &node{g: &graph{ext: hosted}, pkg: &Package{Dir: dir, GoFiles: files, Standard: std}}
	r, refOK := n.parseScan()
	f, fastOK := n.fastScan()
	var err error
	if ref, err = r.encode(); err != nil {
		t.Fatal(err)
	}
	if fast, err = f.encode(); err != nil {
		t.Fatal(err)
	}
	return ref, fast, refOK, fastOK
}

func TestTheFastDemandScanMatchesTheGoParserScan(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sample.go"), []byte(scanSample), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.go"), []byte("package sample\n\nfunc broken( {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, std := range []bool{true, false} {
		ref, fast, refOK, fastOK := scanBoth(t, dir, []string{"sample.go"}, std)
		if !refOK || !fastOK || !bytes.Equal(ref, fast) {
			t.Fatalf("std=%v: ok %v/%v, scans differ:\nref  %q\nfast %q", std, refOK, fastOK, ref, fast)
		}
		if _, _, refOK, fastOK := scanBoth(t, dir, []string{"sample.go", "broken.go"}, std); refOK || fastOK {
			t.Fatalf("std=%v: a syntax error gave ok %v/%v, want false for both", std, refOK, fastOK)
		}
	}
}

func TestTheFastDemandScanMatchesTheGoParserScanOnATree(t *testing.T) {
	root := os.Getenv("VXC_DEMAND_SCAN_TREE")
	if root == "" {
		root = filepath.Join(build.Default.GOROOT, "src", "go")
	}
	byDir := map[string][]string{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			byDir[filepath.Dir(p)] = append(byDir[filepath.Dir(p)], filepath.Base(p))
		}
		return nil
	})
	dirs, files := 0, 0
	for _, dir := range slices.Sorted(func(yield func(string) bool) {
		for k := range byDir {
			if !yield(k) {
				return
			}
		}
	}) {
		for _, std := range []bool{true, false} {
			ref, fast, refOK, fastOK := scanBoth(t, dir, byDir[dir], std)
			if refOK != fastOK || refOK && !bytes.Equal(ref, fast) {
				t.Errorf("%s std=%v: ok %v/%v, scans differ", dir, std, refOK, fastOK)
			}
		}
		dirs++
		files += len(byDir[dir])
	}
	t.Logf("compared %d directories, %d files", dirs, files)
}

func BenchmarkDemandScan(b *testing.B) {
	dir := filepath.Join(build.Default.GOROOT, "src", "net", "http")
	matches, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	var files []string
	for _, m := range matches {
		if !strings.HasSuffix(m, "_test.go") {
			files = append(files, filepath.Base(m))
		}
	}
	n := &node{g: &graph{ext: hosted}, pkg: &Package{Dir: dir, GoFiles: files, Standard: true}}
	for _, c := range []struct {
		name string
		scan func() (demandScan, bool)
	}{{"goparser", n.parseScan}, {"vxparser", n.fastScan}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, ok := c.scan(); !ok {
					b.Fatal("scan failed")
				}
			}
		})
	}
}
