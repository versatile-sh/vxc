package format_test

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/internal/goimports"
)

var goimportsOpts = &goimports.Options{Fragment: true, Comments: true, TabIndent: true, TabWidth: 8}

func goimportsOf(t *testing.T, name string, src []byte, formatOnly bool) []byte {
	t.Helper()
	opt := *goimportsOpts
	opt.FormatOnly = formatOnly
	out, err := goimports.Process(context.Background(), name, src, &opt, nil, "")
	if err != nil {
		t.Fatalf("%s: goimports: %v", name, err)
	}
	return out
}

func TestNativeImportsCases(t *testing.T) {
	cases := []struct {
		name, src  string
		formatOnly bool
		native     bool
	}{
		{"unsorted block", "package a\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\nvar _ = os.Args\n", false, true},
		{"group merged into one run", "package a\n\nimport (\n\t\"github.com/x/y\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\nvar _ = y.Z\n", false, true},
		{"format only unused import kept", "package a\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\n", true, true},
		{"unused import needs fix", "package a\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\n", false, false},
		{"missing import needs fix", "package a\n\nvar _ = fmt.Sprint\n", false, false},
		{"comment in block declines", "package a\n\nimport (\n\t\"os\" // o\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\nvar _ = os.Args\n", true, false},
		{"duplicate spec declines", "package a\n\nimport (\n\t\"fmt\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\n", true, false},
		{"cgo single import", "package a\n\nimport \"C\"\n", true, true},
		{"cgo in block declines", "package a\n\nimport (\n\t\"C\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\n", true, false},
		{"blank line in block declines", "package a\n\nimport (\n\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\n", true, false},
		{"syntax error", "package a\n\nimport (\n\t\"fmt\"\n", true, false},
		{"comment in empty results declines", "package A\nfunc A()(\n/**/){}\n", false, false},
		{"comment in empty method results declines", "package A\nfunc (T) M()(\n/**/){}\n", false, false},
	}
	for _, c := range cases {
		var ck format.Checker
		src := []byte(c.src)
		got, ok := ck.ImportsFormat(src, "", c.formatOnly)
		if ok != c.native {
			t.Errorf("%s: native=%v, want %v", c.name, ok, c.native)
		}
		if !ok {
			continue
		}
		if want := goimportsOf(t, "a.go", src, c.formatOnly); !bytes.Equal(got, want) {
			t.Errorf("%s: native output differs from goimports\n got: %q\nwant: %q", c.name, got, want)
		}
	}
}

func variants(src []byte) map[string][]byte {
	text := string(src)
	open := strings.Index(text, "import (\n")
	if open < 0 {
		return map[string][]byte{"orig": src}
	}
	bodyStart := open + len("import (\n")
	end := strings.Index(text[bodyStart:], "\n)\n")
	if end < 0 {
		return map[string][]byte{"orig": src}
	}
	body := text[bodyStart : bodyStart+end+1]
	lines := strings.SplitAfter(body, "\n")
	lines = lines[:len(lines)-1]
	rebuild := func(ls []string) []byte {
		return []byte(text[:bodyStart] + strings.Join(ls, "") + text[bodyStart+end+1:])
	}
	reversed := make([]string, len(lines))
	for i, l := range lines {
		reversed[len(lines)-1-i] = l
	}
	var ungrouped []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			ungrouped = append(ungrouped, l)
		}
	}
	out := map[string][]byte{
		"orig":      src,
		"reversed":  rebuild(reversed),
		"ungrouped": rebuild(ungrouped),
	}
	if len(lines) > 0 {
		out["duplicated"] = rebuild(append([]string{lines[0]}, lines...))
		out["dropped"] = rebuild(lines[1:])
	}
	out["unused"] = []byte(text[:bodyStart] + "\t\"unsafe\"\n" + text[bodyStart:])
	return out
}

func TestNativeImportsMatchGoimports(t *testing.T) {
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
		for name, v := range variants(src) {
			for _, formatOnly := range []bool{true, false} {
				files++
				got, ok := ck.ImportsFormat(v, "", formatOnly)
				if !ok {
					declined++
					continue
				}
				native++
				want := goimportsOf(t, path, v, formatOnly)
				if bytes.Equal(got, want) {
					same++
					continue
				}
				diff++
				if diff <= 5 {
					t.Errorf("%s (%s, formatOnly=%v): native output differs from goimports", path, name, formatOnly)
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
