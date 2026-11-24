package printer_test

import (
	"bytes"
	"go/build"
	"go/parser"
	stdprinter "go/printer"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/fmt/internal/printer"
	"github.com/versatile-sh/vxc/parser/syntax"
)

var stdlibConfig = stdprinter.Config{Mode: stdprinter.UseSpaces | stdprinter.TabIndent | 1<<30, Tabwidth: 8}

func addPrinterSeeds(f *testing.F) {
	f.Helper()
	inputs, _ := filepath.Glob(filepath.Join(build.Default.GOROOT, "src", "go", "printer", "testdata", "*.input"))
	for _, in := range inputs {
		if data, err := os.ReadFile(in); err == nil {
			f.Add(data)
		}
	}
	f.Add([]byte("package a\n\nvar x = map[string]int{\"a\": 1, \"bb\":   2}\n\nfunc f() {\n\tg(a,\n\t\tb)\n}\n"))
}

func FuzzPrintsAsStdlibPrinter(f *testing.F) {
	addPrinterSeeds(f)
	vp := &syntax.Parser{Bodies: syntax.All}
	var pr printer.Printer
	f.Fuzz(func(t *testing.T, src []byte) {
		fset := token.NewFileSet()
		gf, err := parser.ParseFile(fset, "x.go", src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return
		}
		var want bytes.Buffer
		if stdlibConfig.Fprint(&want, fset, gf) != nil {
			return
		}
		vf, err := vp.Parse(src)
		if err != nil || vf == nil {
			return
		}
		var got bytes.Buffer
		if ok, err := pr.Print(&got, vf); !ok || err != nil {
			return
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("vxc_printer differs from go/printer at %s", firstDiff(want.Bytes(), got.Bytes()))
		}
		vf, _ = vp.Parse(src)
		if pr.Matches(vf, src) != bytes.Equal(want.Bytes(), src) {
			t.Fatalf("Matches disagrees with go/printer on whether the source is formatted")
		}
	})
}
