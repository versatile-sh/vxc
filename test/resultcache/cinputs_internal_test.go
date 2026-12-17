package resultcache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func cModule(t *testing.T, files map[string]string) *load.Package {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, "m", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return &load.Package{ImportPath: "example.com/m/p", Name: "p", Dir: filepath.Join(root, "m", "p"), Cgo: true, CgoFiles: []string{"p.go"}, Module: &load.Module{Path: "example.com/m", Dir: filepath.Join(root, "m")}}
}

func TestACPackageIsKeyedOnlyWhenGoCountsEveryFileItCompiles(t *testing.T) {
	for name, tc := range map[string]struct {
		preamble string
		files    map[string]string
		keyed    bool
	}{
		"nothing but the C library":         {preamble: "#include <stdlib.h>\n#include <sys/none.h>", keyed: true},
		"a header in the folder":            {preamble: "#include \"x.h\"", files: map[string]string{"p/x.h": ""}, keyed: true},
		"a header in the folder by a flag":  {preamble: "#cgo CFLAGS: -DX=1 -O2 -I${SRCDIR}\n#include <x.h>", files: map[string]string{"p/x.h": ""}, keyed: true},
		"an include folder without the one": {preamble: "#cgo CFLAGS: -Iinc\n#include <y.h>", files: map[string]string{"p/inc/x.h": ""}, keyed: true},
		"a header that nobody has yet":      {preamble: "#include \"made.h\""},
		"the header that cgo makes":         {files: map[string]string{"p/a.c": "#include \"_cgo_export.h\"\n"}},
		"a header in a folder below":        {preamble: "#include \"sub/x.h\"", files: map[string]string{"p/sub/x.h": ""}},
		"a header of another folder":        {preamble: "#include \"../shared/x.h\"", files: map[string]string{"shared/x.h": ""}},
		"a C file that a C file includes":   {files: map[string]string{"p/all.c": "#include \"lib/a.c\"\n", "p/lib/a.c": ""}},
		"an include folder of a directive":  {preamble: "#cgo CFLAGS: -I${SRCDIR}/../inc\n#include <x.h>", files: map[string]string{"inc/x.h": ""}},
		"a folder as a word of its own":     {preamble: "#cgo linux CPPFLAGS: -I inc\n#include <x.h>", files: map[string]string{"p/inc/x.h": ""}},
		"after the end of a comment":        {files: map[string]string{"p/a.c": "/* one\ntwo */ # include \"sub/x.h\"\n", "p/sub/x.h": ""}},
		"a kind of file go does not list":   {preamble: "#include \"x.inc\"", files: map[string]string{"p/x.inc": ""}},
		"a header for another system":       {preamble: "#include \"x_plan9.h\"", files: map[string]string{"p/x_plan9.h": ""}},
		"a header with a build line":        {preamble: "#include \"x.h\"", files: map[string]string{"p/x.h": "//go:build never\n\n"}},
		"a name that leaves a folder":       {preamble: "#include \"sub/../x.h\"", files: map[string]string{"p/x.h": "", "p/sub/y.h": ""}},
		"a flag that leaves a folder":       {preamble: "#cgo CFLAGS: -I${SRCDIR}/sub/..\n#include <x.h>", files: map[string]string{"p/x.h": "", "p/sub/y.h": ""}},
		"a name that a macro makes":         {preamble: "#include HEADER"},
		"a folder outside the module":       {preamble: "#cgo CFLAGS: -I../../other\n#include <x.h>"},
		"a header outside the module":       {preamble: "#include \"../../x.h\"", files: map[string]string{"../x.h": ""}},
		"a file asked for with has_include": {preamble: "#if __has_include(\"x.h\")\n#endif"},
		"bytes that the assembler reads":    {files: map[string]string{"p/a.S": ".INCBIN \"x.bin\"\n"}},
		"an archive of the module":          {preamble: "#cgo LDFLAGS: ${SRCDIR}/libx.a"},
		"a folder of libraries":             {preamble: "#cgo LDFLAGS: -L${SRCDIR}/lib -lm"},
		"a linker script":                   {preamble: "#cgo LDFLAGS: -Wl,-Tx.ld"},
		"a flag that names a file":          {preamble: "#cgo CFLAGS: -include x.h"},
		"a flag for the assembler":          {preamble: "#cgo CFLAGS: -Wa,-Isub"},
		"a plug-in of the compiler":         {preamble: "#cgo CFLAGS: -fplugin=./x.so"},
		"a folder with profiles":            {preamble: "#cgo CFLAGS: -fprofile-use=prof"},
		"a quoted flag":                     {preamble: "#cgo CFLAGS: \"-Isub dir\""},
		"pkg-config":                        {preamble: "#cgo pkg-config: x"},
		"a word that goes on below":         {files: map[string]string{"p/a.c": "#inc\\\nlude \"sub/x.h\"\n"}},
		"a comment within the directive":    {files: map[string]string{"p/a.c": "#/**/include \"sub/x.h\"\n"}},
		"another spelling of the sign":      {files: map[string]string{"p/a.c": "%:include \"sub/x.h\"\n"}},
		"Objective-C":                       {files: map[string]string{"p/a.m": ""}},
		"Fortran":                           {files: map[string]string{"p/a.f90": ""}},
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{"p/p.go": "package p\n\n/*\n" + tc.preamble + "\n*/\nimport \"C\"\n"}
			for f, body := range tc.files {
				files[f] = body
			}
			p := cModule(t, files)
			names, err := sourceNames(p.Dir)
			if err != nil {
				t.Fatal(err)
			}
			if got := goCountsAll(p, names); got != tc.keyed {
				t.Fatalf("go counts every input: %v, want %v", got, tc.keyed)
			}
		})
	}
}
