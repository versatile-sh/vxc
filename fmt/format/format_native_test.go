package format_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/internal/gofmt"
)

func TestNativeFormatCases(t *testing.T) {
	cases := []struct {
		name, src string
		simplify  bool
		native    bool
	}{
		{"dirty spacing", "package a\n\nvar x = 1+2\n", false, true},
		{"dirty spacing simplify", "package a\n\nvar x = 1+2\n", true, true},
		{"unsorted imports", "package a\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n", false, false},
		{"simplify literal", "package a\n\nvar x = []T{T{}}\n", true, true},
		{"simplify map key and pointer", "package a\n\nvar x = map[K]*T{K{}: &T{}, {}: {}}\n", true, true},
		{"simplify slice len", "package a\n\nfunc f(s []int) []int { return s[1:len(s)] }\n", true, true},
		{"simplify range blank value", "package a\n\nfunc f(x []int) {\n\tfor i, _ := range x {\n\t}\n}\n", true, true},
		{"simplify range blank key", "package a\n\nfunc f(x []int) {\n\tfor _ = range x {\n\t}\n}\n", true, true},
		{"simplify range both blank", "package a\n\nfunc f(x []int) {\n\tfor _, _ = range x {\n\t}\n}\n", true, true},
		{"comment after bare range", "package a\n\nfunc f(c []int) {\n\tfor range /* c */ c {\n\t}\n}\n", false, true},
		{"comment after blank range", "package a\n\nfunc f(c []int) {\n\tfor _ = range /* c */ c {\n\t}\n}\n", true, true},
		{"comment inside blank range declines", "package a\n\nvar c0 []int\n\nfunc f() {\n\tfor _, _ /* c */ = range c0 {\n\t}\n}\n", true, false},
		{"empty decl declines", "package a\n\nconst ()\n", true, false},
		{"array index composite declines", "package a\n\nvar x = [...][]int{[]int{1}: []int{}}\n", true, false},
		{"simplify literal without -s", "package a\n\nvar x = []T{T{}}\n", false, true},
		{"syntax error", "package a\n\nfunc f() { x := := 1 }\n", false, false},
		{"fragment-free clean", "package a\n\nfunc f() {}\n", true, true},
	}
	for _, c := range cases {
		var ck format.Checker
		src := []byte(c.src)
		got, ok := ck.Format(src, c.simplify)
		if ok != c.native {
			t.Errorf("%s: native=%v, want %v", c.name, ok, c.native)
		}
		if !ok {
			continue
		}
		want, err := gofmt.Source("a.go", src, gofmt.Options{Simplify: c.simplify}, false)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: native output differs from gofmt (err %v)\n got: %q\nwant: %q", c.name, err, got, want)
		}
	}
}

func TestNativeFormatMatchesGofmt(t *testing.T) {
	root := os.Getenv("VX_CHECK_CORPUS")
	if testing.Short() || root == "" {
		t.Skip("set VX_CHECK_CORPUS to a directory of Go files")
	}
	var files, native, same, diff, declined int
	var ck format.Checker
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, simplify := range []bool{false, true} {
			want, werr := gofmt.Source(path, src, gofmt.Options{Simplify: simplify}, false)
			if werr != nil {
				continue
			}
			files++
			got, ok := ck.Format(src, simplify)
			if !ok {
				declined++
				continue
			}
			native++
			if bytes.Equal(got, want) {
				same++
			} else {
				diff++
				if diff <= 5 {
					t.Errorf("%s (simplify=%v): native output differs from gofmt", path, simplify)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("compared=%d native=%d same=%d differ=%d declined=%d", files, native, same, diff, declined)
}
