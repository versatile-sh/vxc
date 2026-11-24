package printer_test

import (
	"bytes"
	"go/parser"
	goprinter "go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/internal/printer"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func TestCorpusPrintsAsGoPrinter(t *testing.T) {
	root := os.Getenv("VX_PRINT_CORPUS")
	if testing.Short() || root == "" {
		t.Skip("set VX_PRINT_CORPUS to a directory of Go files")
	}
	var files, same, skipped, diff int
	vp := &syntax.Parser{Bodies: syntax.All}
	var want, got bytes.Buffer
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		want.Reset()
		if !goPrint(&want, path, src) {
			return nil
		}
		files++
		got.Reset()
		ok, err := vxPrint(&got, vp, src)
		switch {
		case err != nil:
			t.Errorf("%s: %v", path, err)
		case !ok:
			skipped++
		case bytes.Equal(got.Bytes(), want.Bytes()):
			same++
		default:
			diff++
			if diff <= 5 {
				t.Errorf("%s: differs at %s", path, firstDiff(want.Bytes(), got.Bytes()))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("files=%d same=%d skipped=%d differ=%d", files, same, skipped, diff)
	if diff > 0 {
		t.Errorf("%d files differ", diff)
	}
}

var stdConfig = goprinter.Config{Mode: goprinter.UseSpaces | goprinter.TabIndent | 1<<30, Tabwidth: 8}

func vxPrint(buf *bytes.Buffer, vp *syntax.Parser, src []byte) (bool, error) {
	vf, err := vp.Parse(src)
	if err != nil {
		return false, err
	}
	var pr printer.Printer
	return pr.Print(buf, vf)
}

func goPrint(buf *bytes.Buffer, path string, src []byte) bool {
	fset := token.NewFileSet()
	gf, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
	return err == nil && stdConfig.Fprint(buf, fset, gf) == nil
}

func firstDiff(want, got []byte) string {
	i := 0
	for i < len(want) && i < len(got) && want[i] == got[i] {
		i++
	}
	line := bytes.Count(want[:i], []byte("\n")) + 1
	lo := max(0, i-60)
	return "line " + strconv.Itoa(line) + "\nwant: " + quote(want[lo:min(len(want), i+60)]) + "\ngot:  " + quote(got[lo:min(len(got), i+60)])
}

func quote(b []byte) string { return strings.ReplaceAll(string(b), "\t", "→") }
