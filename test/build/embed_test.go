package build_test

import (
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/test/build"
)

var embedFiles = map[string]string{
	"p/p.go":             "package p\n\nimport \"embed\"\n\n//go:embed greeting.txt\nvar Greeting string\n\n//go:embed static\nvar Static embed.FS\n\n//go:embed all:static\nvar All embed.FS\n",
	"p/greeting.txt":     "hello\n",
	"p/static/a.txt":     "a\n",
	"p/static/sub/b.txt": "b\n",
	"p/static/.hidden":   "h\n",
	"p/static/_skip.txt": "s\n",
	"p/testdata/t.txt":   "t\n",
	"p/p_test.go":        "package p\n\nimport (\n\t_ \"embed\"\n\t\"io/fs\"\n\t\"testing\"\n)\n\n//go:embed testdata/*.txt\nvar fixtures string\n\nfunc TestEmbed(t *testing.T) {\n\tfor _, fsys := range []fs.FS{Static, All} {\n\t\t_ = fs.WalkDir(fsys, \".\", func(p string, d fs.DirEntry, err error) error {\n\t\t\tt.Log(p)\n\t\t\treturn err\n\t\t})\n\t}\n\tt.Log(Greeting, fixtures)\n}\n",
	"p/x_test.go":        "package p_test\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed greeting.txt\nvar greeting []byte\n\nfunc TestExternal(t *testing.T) { t.Log(string(greeting)) }\n",
}

func TestAnEmbedPackageBuildsAndRunsLikeGoTestsBinary(t *testing.T) {
	environ := env(t)
	dir := setup(t, fixture{goVersion: "1.27", files: embedFiles})
	pdir := filepath.Join(dir, "p")
	ref := filepath.Join(t.TempDir(), "ref.test")
	goTestC(t, pdir, ref)
	bin := filepath.Join(t.TempDir(), "native.test")
	pkg := build.Package{
		ImportPath: "example.com/m/p", Dir: pdir, ModulePath: "example.com/m", GoVersion: "1.27",
		GoFiles: []string{"p.go"}, TestGoFiles: []string{"p_test.go"}, XTestGoFiles: []string{"x_test.go"},
	}
	if err := build.Build(t.Context(), build.Request{Package: pkg, Binary: bin, Work: t.TempDir(), Env: environ}); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"-test.v=true"}, {}} {
		wantCode, want := runBinary(t, ref, pdir, args...)
		gotCode, got := runBinary(t, bin, pdir, args...)
		want, got = durations.ReplaceAllString(want, "D"), durations.ReplaceAllString(got, "D")
		if wantCode != gotCode || want != got {
			t.Errorf("%v: exit go test -c %d, native %d\ngo test -c:\n%s\nnative:\n%s", args, wantCode, gotCode, want, got)
		}
	}
}
