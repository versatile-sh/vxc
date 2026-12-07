package gocmd

import (
	"go/token"
	"slices"
	"testing"
)

func TestCgoDirectivesNameTheFoldersTheyRead(t *testing.T) {
	linux := buildContext{goos: "linux", goarch: "amd64", tags: []string{"mine"}}
	cases := map[string][]string{
		"// #cgo darwin LDFLAGS: -L/usr/local/lib\n":                   nil,
		"// #cgo darwin,amd64 !linux CFLAGS: -I/usr/local/include\n":   nil,
		"// #cgo !mine CFLAGS: -I/opt/x\n":                             nil,
		"//go:build other\n\npackage a\n// #cgo CFLAGS: -I/opt/x\n":    nil,
		"//go:build windows || !cgo && other\n// #cgo CFLAGS: -I/x\n":  nil,
		"// #cgo CFLAGS: -DV=\"\" -DROOT=/opt/x -DNAME='a b'\n":        nil,
		"// #cgo linux,amd64 darwin CFLAGS: -I/opt/x\n":                {"d/opt/x"},
		"// #cgo mine,!windows CFLAGS: -I/opt/x\n":                     {"d/opt/x"},
		"// #cgo cgo,go1.30 CFLAGS: -I/opt/x\n":                        {"d/opt/x"},
		"//go:build unix && mine\n\npackage a\n// #cgo CFLAGS: -I/x\n": {"d/x"},
		"package a\n\n//go:build other\n// #cgo CFLAGS: -I/opt/x\n":    {"d/opt/x"},
		"/*\n//go:build other\n*/\npackage a\n// #cgo CFLAGS: -I/x\n":  {"d/x"},
		"// #cgo CFLAGS: \"-I/opt/a b\"\n":                             {"d/opt/a b"},
		"// #cgo CFLAGS: -I\"/opt/x\n":                                 {refUnknown},
		"package a\n":                                                  nil,
		"// #cgo CFLAGS: -O2 -Wall -DX=1 -std=c11\n":                   nil,
		"// #cgo CFLAGS: -I${SRCDIR}/inc -I. -isystem /opt/x\n":        {"d${SRCDIR}/inc", "d.", "d/opt/x"},
		"/*\n#cgo linux,amd64 LDFLAGS: -L${SRCDIR}/lib -lfoo\n*/":      {"d${SRCDIR}/lib"},
		"// #cgo LDFLAGS: ${SRCDIR}/libfoo.a -framework Metal\n":       {"d${SRCDIR}/libfoo.a"},
		"// #cgo CFLAGS: --sysroot=/opt/sdk -include cfg.h\n":          {"d/opt/sdk", "dcfg.h"},
		"// #cgo pkg-config: gtk+-3.0\n":                               {refUnknown},
		"// #cgo LDFLAGS: -Wl,-rpath,${SRCDIR}/lib\n":                  {refUnknown},
		"// #cgo CFLAGS: -Wp,-I,/opt/x\n":                              {refUnknown},
		"// #cgo CFLAGS: -I$HOME/include\n":                            {refUnknown},
		"// #cgo CFLAGS: -I\n":                                         {refUnknown},
		"// #cgo CFLAGS\n":                                             {refUnknown},
	}
	for src, want := range cases {
		got := linux.refs("a.go", cgoLines([]byte(src)))
		if _, _, cgo := header(token.NewFileSet(), "a.go", []byte("package a\n\nvar s = `\n#cgo pkg-config: x\n`\n")); cgo {
			t.Fatal("a file that does not import C has no cgo directives")
		}
		if !slices.Equal(got, want) {
			t.Errorf("the folders of %q are %q, want %q", src, got, want)
		}
	}
	names := map[string]bool{"a.go": false, "a_linux.go": false, "a_linux_amd64_test.go": false, "linux.go": false, "a_darwin.go": true,
		"a_arm64.go": true, "a_linux_arm64.go": true, "a_windows_test.go": true, "darwin_other.go": false}
	for name, want := range names {
		if got := linux.refs(name, []string{"#cgo pkg-config: x"}) == nil; got != want {
			t.Errorf("%s: excluded = %v, want %v", name, got, want)
		}
	}
}
