package scan

import (
	"bytes"
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var corpora = []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"}

type snapshot struct {
	Kinds           []Kind
	Offs, Ends      []uint32
	Errs            []Error
	Dirs            []LineDirective
	Comments, Pairs []uint32
	Balanced        bool
	TextLen         int
}

func snap(s *Scanner) snapshot {
	pairs, balanced := s.Brackets()
	c := func(v []uint32) []uint32 { return append([]uint32{}, v...) }
	return snapshot{
		append([]Kind{}, s.Kinds()...), c(s.Offsets()), c(s.Ends()), append([]Error{}, s.Errors()...),
		append([]LineDirective{}, s.LineDirectives()...), c(s.Comments()), c(pairs), balanced, s.Len(),
	}
}

func diffRef(fresh, reused *Scanner, src []byte) string {
	var ref Scanner
	_ = ref.scanRef(src)
	want := snap(&ref)
	for name, s := range map[string]*Scanner{"fresh": fresh, "reused": reused} {
		_ = s.Scan(src)
		if got := snap(s); !reflect.DeepEqual(got, want) {
			return fmt.Sprintf("%s scanner differs from the reference scanner", name)
		}
	}
	return ""
}

func checkRef(t *testing.T, reused *Scanner, name string, src []byte) {
	t.Helper()
	if d := diffRef(new(Scanner), reused, src); d != "" {
		t.Errorf("%s: %s", name, d)
	}
}

func TestEdgeCasesMatchReference(t *testing.T) {
	var s Scanner
	for _, src := range edgeCases {
		checkRef(t, &s, fmt.Sprintf("%q", src), []byte(src))
	}
}

func TestShiftedSourcesMatchReference(t *testing.T) {
	seeds := []string{filepath.Join(build.Default.GOROOT, "src", "go", "scanner", "scanner.go"), filepath.Join(build.Default.GOROOT, "src", "fmt", "print.go")}
	var s Scanner
	for _, path := range seeds {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i := range 131 {
			checkRef(t, &s, fmt.Sprintf("%s[%d:]", path, i), src[i:])
			checkRef(t, &s, fmt.Sprintf("%s[:%d]", path, 4096+i), src[:4096+i])
		}
	}
	long := strings.Repeat("a", 200) + " " + strings.Repeat(" \t", 150) + strings.Repeat("\n", 70) + "b" + strings.Repeat("_9", 90)
	for i := range 130 {
		checkRef(t, &s, fmt.Sprintf("long[%d:]", i), []byte(long[i:]))
	}
}

func TestTreesMatchReference(t *testing.T) {
	roots := []string{filepath.Join(build.Default.GOROOT, "src"), filepath.Join(build.Default.GOROOT, "test")}
	if dir := os.Getenv("VX_SCAN_CORPUS"); dir != "" {
		for _, name := range corpora {
			roots = append(roots, filepath.Join(dir, name))
		}
	}
	if testing.Short() {
		roots = roots[:1]
	}
	var s Scanner
	for _, root := range roots {
		files := 0
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files++
			checkRef(t, &s, path, src)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d files", root, files)
	}
}

func FuzzMatchesReference(f *testing.F) {
	for _, src := range edgeCases {
		f.Add([]byte(src))
	}
	var s Scanner
	f.Fuzz(func(t *testing.T, src []byte) {
		for _, in := range [][]byte{src, append(append([]byte{}, src...), "                                \n"...), bytes.Repeat(src, 3)} {
			checkRef(t, &s, fmt.Sprintf("%q", in), in)
		}
	})
}
