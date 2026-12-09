package gomod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/gomod"
)

const directives = `// Package comment, kept apart by the blank line.

// Deprecated: use example.com/new
module example.com/m

go 1.21.0
toolchain go1.22.1
godebug default=go1.21
godebug (
	panicnil=1
	x=a=b
)
require example.com/a v1.2.3
require (
	example.com/b v1.0.0 // indirect
	example.com/c v1.1 // indirect; kept for tests
	"example.com/d" v2.0.0+incompatible
	example.com/e/v2 v2.1.0+meta
	gopkg.in/yaml.v3 v3.0.1 //indirect
	example.com/f v1.0.0 // not indirect
)
exclude example.com/a v1.2.4
replace example.com/a => ../a
replace example.com/b v1.0.0 => example.com/b2 v1.0.1
retract v1.0.0 // published by accident
retract [v1.1.0, v1.2.0]
retract (
	// broken build
	v0.9.0
)
tool example.com/a/cmd/x
ignore ./node_modules
`

func TestParseReadsEveryDirective(t *testing.T) {
	f, err := gomod.Parse("go.mod", []byte(directives))
	if err != nil {
		t.Fatal(err)
	}
	want := &gomod.File{
		Module:    &gomod.Module{Path: "example.com/m", Deprecated: "use example.com/new"},
		Go:        "1.21.0",
		Toolchain: "go1.22.1",
		Godebug:   []gomod.Godebug{{Key: "default", Value: "go1.21"}, {Key: "panicnil", Value: "1"}, {Key: "x", Value: "a=b"}},
		Require: []gomod.Require{
			{Mod: gomod.Version{Path: "example.com/a", Version: "v1.2.3"}},
			{Mod: gomod.Version{Path: "example.com/b", Version: "v1.0.0"}, Indirect: true},
			{Mod: gomod.Version{Path: "example.com/c", Version: "v1.1.0"}, Indirect: true},
			{Mod: gomod.Version{Path: "example.com/d", Version: "v2.0.0+incompatible"}},
			{Mod: gomod.Version{Path: "example.com/e/v2", Version: "v2.1.0"}},
			{Mod: gomod.Version{Path: "gopkg.in/yaml.v3", Version: "v3.0.1"}, Indirect: true},
			{Mod: gomod.Version{Path: "example.com/f", Version: "v1.0.0"}},
		},
		Exclude: []gomod.Version{{Path: "example.com/a", Version: "v1.2.4"}},
		Replace: []gomod.Replace{
			{Old: gomod.Version{Path: "example.com/a"}, New: gomod.Version{Path: "../a"}},
			{Old: gomod.Version{Path: "example.com/b", Version: "v1.0.0"}, New: gomod.Version{Path: "example.com/b2", Version: "v1.0.1"}},
		},
		Retract: []gomod.Retract{
			{Low: "v1.0.0", High: "v1.0.0", Rationale: "published by accident"},
			{Low: "v1.1.0", High: "v1.2.0"},
			{Low: "v0.9.0", High: "v0.9.0", Rationale: "broken build"},
		},
		Tool:   []string{"example.com/a/cmd/x"},
		Ignore: []string{"./node_modules"},
	}
	if !reflect.DeepEqual(f, want) {
		t.Errorf("Parse:\n got %+v\nwant %+v", f, want)
	}
}

func TestParseTakesBlockCommentsWhenALineHasNone(t *testing.T) {
	src := "module m\n// all of these\nretract (\n\tv1.0.0\n\t// own reason\n\tv1.1.0\n\n\tv1.2.0\n)\n"
	f, err := gomod.Parse("go.mod", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := []gomod.Retract{
		{Low: "v1.0.0", High: "v1.0.0", Rationale: "all of these"},
		{Low: "v1.1.0", High: "v1.1.0", Rationale: "own reason"},
		{Low: "v1.2.0", High: "v1.2.0"},
	}
	if !reflect.DeepEqual(f.Retract, want) {
		t.Errorf("Retract = %+v, want %+v", f.Retract, want)
	}
}

func TestParseDeprecation(t *testing.T) {
	for _, tc := range []struct{ comments, want string }{
		{"// Deprecated: gone\n", "gone"},
		{"// Deprecated:gone\n", "gone"},
		{"// Intro.\n//\n// Deprecated: gone\n// for good\n//\n// Trailer.\n", "gone\nfor good"},
		{"// Intro.\n// Deprecated: not a paragraph start\n", ""},
		{"// deprecated: lower case\n", ""},
		{"", ""},
	} {
		f, err := gomod.Parse("go.mod", []byte(tc.comments+"module example.com/m\n"))
		if err != nil {
			t.Fatal(err)
		}
		if f.Module.Deprecated != tc.want {
			t.Errorf("%q: Deprecated = %q, want %q", tc.comments, f.Module.Deprecated, tc.want)
		}
	}
}

func TestParseReadsCRLF(t *testing.T) {
	f, err := gomod.Parse("go.mod", []byte("module m\r\ngo 1.22\r\nrequire example.com/a v1.0.0 // indirect\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if f.Go != "1.22" || len(f.Require) != 1 || !f.Require[0].Indirect {
		t.Errorf("Parse = %+v", f)
	}
}

func TestParseRejects(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"module m\n/* c */\n", "go.mod:2: mod files must use // comments (not /* */ comments)"},
		{"module m\nrequire (\n", "unterminated block started at go.mod:2:1"},
		{"module m\nrequire (\n\texample.com/a v1.0.0\n) x\n", "syntax error (expected newline after closing paren)"},
		{"module m\ngo 1.21\ngo 1.22\n", "go.mod:3: repeated go statement"},
		{"module m\nmodule n\n", "go.mod:2: repeated module statement"},
		{"module m\ngo 1.21.x\n", "invalid go version '1.21.x': must match format 1.23.0"},
		{"module m\ntoolchain 1.22\n", "invalid toolchain version '1.22'"},
		{"module m\nrequire example.com/a 1.2.3\n", `go.mod:2: require example.com/a: version "1.2.3" invalid: must be of the form v1.2.3`},
		{"module m\nrequire (\n\texample.com/a 1.0\n)\n", `go.mod:3:2: require example.com/a: version "1.0" invalid: must be of the form v1.2.3`},
		{"module m\nrequire example.com/a/v2 v1.0.0\n", `require example.com/a/v2: version "v1.0.0" invalid: should be v2, not v1`},
		{"module m\nrequire example.com/a v2.0.0\n", "should be v0 or v1, not v2"},
		{"module m\nrequire example.com/a/v1 v1.0.0\n", "go.mod:2: invalid module path"},
		{"module m\nrequire example.com/a\n", "usage: require module/path v1.2.3"},
		{"module m\nreplace example.com/a => example.com/b\n", "replacement module without version must be directory path"},
		{"module m\nreplace example.com/a => example.com/b@v1.0.0\n", "not 'path@version'"},
		{"module m\nreplace example.com/a => ./b v1.0.0\n", `replacement module directory path "./b" cannot have version`},
		{"module m\nfrob x\n", "go.mod:2: unknown directive: frob"},
		{"module m\nfrob (\n)\n", "go.mod:2: unknown block type: frob"},
		{"module `m`\n", "unquoted string cannot contain quote"},
		{"module \"m\n", "go.mod:1:10: unexpected newline in string"},
		{"module \"m", "go.mod:1:8: unexpected EOF in string"},
		{"module m\x01\n", "unexpected input character"},
		{"module m\nretract v1.0.0 extra\n", `unexpected token after version: "extra"`},
		{"module m\nretract [v1.0.0 v1.1.0]\n", "expected ',' after version"},
		{"module m\ngodebug foo\n", "usage: godebug key=value"},
	} {
		_, err := gomod.Parse("go.mod", []byte(tc.src))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Parse(%q) = %v, want an error containing %q", tc.src, err, tc.want)
		}
	}
}

func TestParseLaxKeepsOnlyWhatADependencyNeeds(t *testing.T) {
	src := "module example.com/dep\ngo 1.21.0-foo\ntoolchain go1.22\ngodebug a=b\nreplace example.com/x => ../x\n" +
		"exclude example.com/y v1.0.0\ntool example.com/t\nfrobnicate on\nnewblock (\n\tstuff\n)\n" +
		"require example.com/z v1.0.0 // indirect\nretract (bad\nretract v0.1.0 later\nignore ./x\n"
	if _, err := gomod.Parse("go.mod", []byte(src)); err == nil {
		t.Fatal("Parse accepted a file only ParseLax reads")
	}
	f, err := gomod.ParseLax("go.mod", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := &gomod.File{
		Module:  &gomod.Module{Path: "example.com/dep"},
		Go:      "1.21",
		Require: []gomod.Require{{Mod: gomod.Version{Path: "example.com/z", Version: "v1.0.0"}, Indirect: true}},
		Retract: []gomod.Retract{{Low: "v0.1.0", High: "v0.1.0"}},
		Ignore:  []string{"./x"},
	}
	if !reflect.DeepEqual(f, want) {
		t.Errorf("ParseLax:\n got %+v\nwant %+v", f, want)
	}
}

func TestParseLaxGoVersions(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"1.21", "1.21"},
		{"1.21.3", "1.21.3"},
		{"1.21rc1", "1.21rc1"},
		{"v1.21.0", "1.21"},
		{"1.21-pre", "1.21"},
		{"1.2a", "1.2"},
		{"v1.21", ""},
		{"1.01x", ""},
		{"0.1x", ""},
	} {
		f, err := gomod.ParseLax("go.mod", []byte("go "+tc.in+"\n"))
		if tc.want == "" {
			if err == nil {
				t.Errorf("go %s: ParseLax accepted it as %q", tc.in, f.Go)
			}
			continue
		}
		if err != nil || f.Go != tc.want {
			t.Errorf("go %s: ParseLax = %v, %v; want %q", tc.in, f, err, tc.want)
		}
	}
}

func TestParseWork(t *testing.T) {
	src := "go 1.23.0\ntoolchain go1.23.4\ngodebug asynctimerchan=1\nuse ./a\nuse (\n\t../b\n\t\"./c d\" // comment\n)\n" +
		"replace example.com/x v1.0.0 => ./x\nreplace example.com/y => example.com/z v1.2.0\n"
	w, err := gomod.ParseWork("go.work", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := &gomod.Work{
		Go:        "1.23.0",
		Toolchain: "go1.23.4",
		Godebug:   []gomod.Godebug{{Key: "asynctimerchan", Value: "1"}},
		Use:       []string{"./a", "../b", "./c d"},
		Replace: []gomod.Replace{
			{Old: gomod.Version{Path: "example.com/x", Version: "v1.0.0"}, New: gomod.Version{Path: "./x"}},
			{Old: gomod.Version{Path: "example.com/y"}, New: gomod.Version{Path: "example.com/z", Version: "v1.2.0"}},
		},
	}
	if !reflect.DeepEqual(w, want) {
		t.Errorf("ParseWork:\n got %+v\nwant %+v", w, want)
	}
}

func TestParseWorkRejects(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"go 1.21\nrequire example.com/a v1.0.0\n", "go.work:2: unknown directive: require"},
		{"go (\n)\n", "go.work:1: unknown block type: go"},
		{"go 1.21.x\n", "invalid go version"},
		{"go v1.21.0\n", "invalid go version"},
		{"use a b\n", "usage: use local/dir"},
	} {
		_, err := gomod.ParseWork("go.work", []byte(tc.src))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("ParseWork(%q) = %v, want an error containing %q", tc.src, err, tc.want)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte(directives))
	f.Add([]byte("module m\nrequire (\n"))
	f.Add([]byte("go 1.21\nuse (\n\t./a\n)\n"))
	f.Add([]byte("module \"m\\\""))
	f.Add([]byte("retract [v1.0.0, v1.1.0] x\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = gomod.ParseWork("go.work", data)
		strict, err := gomod.Parse("go.mod", data)
		lax, laxErr := gomod.ParseLax("go.mod", data)
		if err != nil {
			return
		}
		if laxErr != nil {
			t.Fatalf("Parse accepted what ParseLax rejects: %v\n%q", laxErr, data)
		}
		strict.Toolchain, strict.Godebug, strict.Exclude, strict.Replace, strict.Tool = "", nil, nil, nil, nil
		if !reflect.DeepEqual(strict, lax) {
			t.Fatalf("ParseLax differs from Parse on what both keep:\n lax %+v\nstrict %+v\n%q", lax, strict, data)
		}
	})
}
