package gocmd_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/gocmd"
)

type memoCase struct {
	t     *testing.T
	dir   string
	memo  *gocmd.Memo
	runs  int
	call  gocmd.Call
	out   func() []byte
	clock time.Time
}

func newMemoCase(t *testing.T, files map[string]string) *memoCase {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		writeFile(t, filepath.Join(dir, name), body)
	}
	cacheDir := t.TempDir()
	c := &memoCase{t: t, dir: dir}
	now := func() time.Time { return c.clock }
	store, err := cache.Open(filepath.Join(cacheDir, "lint"), now)
	if err != nil {
		t.Fatal(err)
	}
	c.memo = &gocmd.Memo{Files: store, EnvDir: filepath.Join(cacheDir, "load"), Now: now, Eager: true}
	c.call = gocmd.Call{Dir: dir, Environ: os.Environ(), Args: []string{"list", "-e", "-deps", "-test", "./..."}}
	c.out = func() []byte {
		var b []byte
		for _, d := range []string{dir, filepath.Join(dir, "a")} {
			line, _ := json.Marshal(map[string]string{"Dir": d})
			b = append(b, line...)
		}
		return b
	}
	c.settle()
	return c
}

func (c *memoCase) settle() { c.clock = time.Now().Add(time.Hour) }

func (c *memoCase) output() []byte {
	c.t.Helper()
	out, err := c.memo.Output(c.t.Context(), c.call, func() ([]byte, error) {
		c.runs++
		return c.out(), nil
	})
	if err != nil {
		c.t.Fatal(err)
	}
	return out
}

func (c *memoCase) wantRuns(n int, why string) {
	c.t.Helper()
	c.output()
	if c.runs != n {
		c.t.Fatalf("%s: the go command ran %d times, want %d", why, c.runs, n)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

var module = map[string]string{
	"go.mod":      "module example.com/m\n\ngo 1.22\n",
	"go.sum":      "",
	"m.go":        "package m\n\nimport _ \"example.com/m/a\"\n",
	"a/a.go":      "//go:build !never\n\npackage a\n\nfunc A() int { return 1 }\n",
	"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(*testing.T) {}\n",
	"a/a_amd64.s": "#include \"textflag.h\"\n",
	"a/README":    "notes\n",
}

func TestAnUnchangedTreeRunsTheGoCommandOnce(t *testing.T) {
	c := newMemoCase(t, module)
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	c.wantRuns(1, "no edit again")
}

func TestEveryInputOfGoListRunsItAgain(t *testing.T) {
	edits := []struct {
		name string
		edit func(c *memoCase)
	}{
		{"a new Go file", func(c *memoCase) { writeFile(t, filepath.Join(c.dir, "a/b.go"), "package a\n") }},
		{"a removed Go file", func(c *memoCase) { _ = os.Remove(filepath.Join(c.dir, "a/a_test.go")) }},
		{"a new assembly file", func(c *memoCase) { writeFile(t, filepath.Join(c.dir, "a/b_amd64.s"), "\n") }},
		{"a build constraint in an assembly file", func(c *memoCase) {
			writeFile(t, filepath.Join(c.dir, "a/a_amd64.s"), "//go:build never\n\n#include \"textflag.h\"\n")
		}},
		{"a new test function", func(c *memoCase) {
			writeFile(t, filepath.Join(c.dir, "a/a_test.go"), "package a\n\nimport \"testing\"\n\nfunc TestA(*testing.T) {}\n\nfunc TestB(*testing.T) {}\n")
		}},
		{"a renamed file", func(c *memoCase) {
			_ = os.Rename(filepath.Join(c.dir, "a/a.go"), filepath.Join(c.dir, "a/a_linux.go"))
		}},
		{"a new package directory", func(c *memoCase) { writeFile(t, filepath.Join(c.dir, "b/b.go"), "package b\n") }},
		{"a renamed package", func(c *memoCase) {
			writeFile(t, filepath.Join(c.dir, "a/a.go"), "//go:build !never\n\npackage z\n\nfunc A() int { return 1 }\n")
		}},
		{"a changed build tag", func(c *memoCase) {
			writeFile(t, filepath.Join(c.dir, "a/a.go"), "//go:build never\n\npackage a\n\nfunc A() int { return 1 }\n")
		}},
		{"a new import", func(c *memoCase) {
			writeFile(t, filepath.Join(c.dir, "a/a.go"), "//go:build !never\n\npackage a\n\nimport _ \"fmt\"\n\nfunc A() int { return 1 }\n")
		}},
		{"an edited go.mod", func(c *memoCase) { writeFile(t, filepath.Join(c.dir, "go.mod"), "module example.com/m\n\ngo 1.23\n") }},
		{"an edited go.sum", func(c *memoCase) { writeFile(t, filepath.Join(c.dir, "go.sum"), "example.com/x v1.0.0 h1:x=\n") }},
		{"a new go.work", func(c *memoCase) { writeFile(t, filepath.Join(c.dir, "go.work"), "go 1.22\n\nuse .\n") }},
		{"a new vendor/modules.txt", func(c *memoCase) { writeFile(t, filepath.Join(c.dir, "vendor/modules.txt"), "# explicit\n") }},
		{"a changed GOFLAGS", func(c *memoCase) { c.call.Environ = append(c.call.Environ, "GOFLAGS=-tags=x") }},
		{"a changed GOOS", func(c *memoCase) { c.call.Environ = append(c.call.Environ, "GOOS=plan9") }},
		{"a changed GOARCH", func(c *memoCase) { c.call.Environ = append(c.call.Environ, "GOARCH=arm64") }},
		{"a changed GOEXPERIMENT", func(c *memoCase) { c.call.Environ = append(c.call.Environ, "GOEXPERIMENT=noregabi") }},
		{"a changed CGO_ENABLED", func(c *memoCase) { c.call.Environ = append(c.call.Environ, "CGO_ENABLED=0") }},
		{"a changed CGO_CFLAGS", func(c *memoCase) { c.call.Environ = append(c.call.Environ, "CGO_CFLAGS=-DX=1") }},
		{"a changed CC", func(c *memoCase) { c.call.Environ = append(c.call.Environ, "CC=clang-none") }},
		{"a changed PKG_CONFIG_PATH", func(c *memoCase) { c.call.Environ = append(c.call.Environ, "PKG_CONFIG_PATH=/nowhere") }},
		{"other build tags", func(c *memoCase) { c.call.Args = append(c.call.Args, "-tags=x") }},
		{"another toolchain", func(c *memoCase) {
			real, err := lookPath()
			if err != nil {
				t.Fatal(err)
			}
			bin := t.TempDir()
			if err := os.Symlink(real, filepath.Join(bin, "go")); err != nil {
				t.Fatal(err)
			}
			c.call.Environ = append(c.call.Environ, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		}},
	}
	for _, e := range edits {
		t.Run(e.name, func(t *testing.T) {
			c := newMemoCase(t, module)
			c.wantRuns(1, "cold")
			c.wantRuns(1, "no edit")
			e.edit(c)
			c.settle()
			c.wantRuns(2, e.name)
			c.wantRuns(2, "no edit after "+e.name)
		})
	}
}

func TestABodyEditRunsListAgainOnlyWhenTheCommandCompiles(t *testing.T) {
	for _, content := range []bool{false, true} {
		c := newMemoCase(t, module)
		c.call.Content = content
		c.wantRuns(1, "cold")
		writeFile(t, filepath.Join(c.dir, "a/a.go"), "//go:build !never\n\npackage a\n\nfunc A() int { return 22 }\n")
		c.settle()
		want := 1
		if content {
			want = 2
		}
		c.wantRuns(want, "a body edit")
		writeFile(t, filepath.Join(c.dir, "a/README"), "other notes\n")
		c.settle()
		if content {
			want++
		}
		c.wantRuns(want, "a non-Go file edit")
	}
}

func TestAnEditedCHeaderRunsTheCgoPreprocessorAgain(t *testing.T) {
	files := map[string]string{"go.mod": module["go.mod"], "m.go": module["m.go"], "a/a.go": "package a\n\n// #include \"a.h\"\nimport \"C\"\n", "a/a.h": "#define X 1\n"}
	c := newMemoCase(t, files)
	c.call.Content = true
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	writeFile(t, filepath.Join(c.dir, "a/a.h"), "#define X 22\n")
	c.settle()
	c.wantRuns(2, "an edited header")
}

func TestAnEmbeddedFileIsPartOfTheKey(t *testing.T) {
	files := map[string]string{"go.mod": module["go.mod"], "m.go": module["m.go"],
		"a/a.go":           "package a\n\nimport _ \"embed\"\n\n//go:embed testdata\nvar s string\n",
		"a/testdata/x.txt": "x\n"}
	c := newMemoCase(t, files)
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	writeFile(t, filepath.Join(c.dir, "a/testdata/y.txt"), "y\n")
	c.settle()
	c.wantRuns(2, "a new embedded file")
}

func TestATreeThatChangedWhileGoRanIsNotKept(t *testing.T) {
	c := newMemoCase(t, module)
	c.clock = time.Now()
	c.wantRuns(1, "a fresh tree")
	c.wantRuns(2, "a tree that may have changed while go ran")
	c.settle()
	c.wantRuns(3, "settled")
	c.wantRuns(3, "no edit")
}

func TestAFailedOrErroneousListingIsNotKept(t *testing.T) {
	c := newMemoCase(t, module)
	c.out = func() []byte { return []byte(`{"Dir":"` + c.dir + `","Error":{"Err":"no network"}}`) }
	c.wantRuns(1, "cold")
	c.wantRuns(2, "a listing with a package error")
}

func TestAKeptOutputNamingAMissingBuildFileRunsAgain(t *testing.T) {
	c := newMemoCase(t, module)
	built := filepath.Join(t.TempDir(), "cgo-d")
	writeFile(t, built, "package a\n")
	c.out = func() []byte {
		line, _ := json.Marshal(map[string]any{"Dir": filepath.Join(c.dir, "a"), "CompiledGoFiles": []string{built}})
		return line
	}
	c.call.Content = true
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	_ = os.Remove(built)
	c.wantRuns(2, "a trimmed build cache")
}

func TestANilMemoAlwaysRuns(t *testing.T) {
	var m *gocmd.Memo
	runs := 0
	for range 2 {
		if _, err := m.Output(t.Context(), gocmd.Call{}, func() ([]byte, error) { runs++; return nil, nil }); err != nil {
			t.Fatal(err)
		}
	}
	if runs != 2 {
		t.Fatalf("runs = %d, want 2", runs)
	}
}

func lookPath() (string, error) {
	p, err := exec.LookPath("go")
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}

func TestAHeaderInAnIgnoredDirectoryRunsTheCgoPreprocessorAgain(t *testing.T) {
	files := map[string]string{"go.mod": module["go.mod"], "m.go": module["m.go"],
		"a/a.go":         "package a\n\n// #cgo CFLAGS: -I${SRCDIR}/../_include\n// #include \"x.h\"\nimport \"C\"\n",
		"_include/x.h":   "#define X 1\n",
		"testdata/y.h":   "#define Y 1\n",
		".git/HEAD":      "ref: refs/heads/main\n",
		"a/link/missing": ""}
	c := newMemoCase(t, files)
	if err := os.Symlink(filepath.Join(c.dir, "a"), filepath.Join(c.dir, "a/self")); err != nil {
		t.Fatal(err)
	}
	c.call.Content = true
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	writeFile(t, filepath.Join(c.dir, ".git/HEAD"), "ref: refs/heads/other\n")
	c.settle()
	c.wantRuns(1, "a git checkout of nothing the build reads")
	writeFile(t, filepath.Join(c.dir, "_include/x.h"), "#define X 22\n")
	c.settle()
	c.wantRuns(2, "an edited header under an underscore directory")
	writeFile(t, filepath.Join(c.dir, "testdata/y.h"), "#define Y 22\n")
	c.settle()
	c.wantRuns(3, "an edited header under testdata")
}

func (c *memoCase) neverKept(why string) {
	c.t.Helper()
	for n := range 3 {
		c.settle()
		c.wantRuns(n+1, why)
	}
}

func goEnv(t *testing.T, name string) string {
	t.Helper()
	out, err := exec.Command("go", "env", name).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestACommandWithAnInputTheMemoCannotFollowIsNeverKept(t *testing.T) {
	cgo := func(preamble string) map[string]string {
		return map[string]string{"go.mod": module["go.mod"], "m.go": module["m.go"], "a/a.go": "package a\n\n" + preamble + "import \"C\"\n"}
	}
	cases := []struct {
		name  string
		files map[string]string
		setup func(c *memoCase)
	}{
		{"a workspace file outside the tree", module, func(c *memoCase) {
			work := filepath.Join(t.TempDir(), "go.work")
			writeFile(t, work, "go 1.22\n\nuse "+c.dir+"\n")
			c.call.Environ = append(c.call.Environ, "GOWORK="+work)
		}},
		{"a workspace file under another name", module, func(c *memoCase) {
			writeFile(t, filepath.Join(c.dir, "other.work"), "go 1.22\n\nuse .\n")
			c.call.Environ = append(c.call.Environ, "GOWORK="+filepath.Join(c.dir, "other.work"))
		}},
		{"-modfile in GOFLAGS", module, func(c *memoCase) {
			alt := filepath.Join(t.TempDir(), "alt.mod")
			writeFile(t, alt, module["go.mod"])
			c.call.Environ = append(c.call.Environ, "GOFLAGS=-modfile="+alt)
		}},
		{"-overlay", module, func(c *memoCase) {
			overlay := filepath.Join(t.TempDir(), "overlay.json")
			writeFile(t, overlay, "{}\n")
			c.call.Args = append(c.call.Args, "-overlay="+overlay)
		}},
		{"a flag the memo does not know", module, func(c *memoCase) { c.call.Args = append(c.call.Args, "-pgo=default.pgo") }},
		{"a GOFLAGS flag the memo does not know", module, func(c *memoCase) {
			c.call.Environ = append(c.call.Environ, "GOFLAGS=-toolexec=true")
		}},
		{"another go command", module, func(c *memoCase) { c.call.Args[0] = "vet" }},
		{"GO111MODULE=off", module, func(c *memoCase) { c.call.Environ = append(c.call.Environ, "GO111MODULE=off") }},
		{"no go.mod", map[string]string{"m.go": "package m\n"}, func(*memoCase) {}},
		{"a go wrapper on PATH", module, func(c *memoCase) {
			real, err := lookPath()
			if err != nil {
				t.Fatal(err)
			}
			bin := t.TempDir()
			if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\nexec "+real+" \"$@\"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			c.call.Environ = append(c.call.Environ, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		}},
		{"another GOROOT", module, func(c *memoCase) { c.call.Environ = append(c.call.Environ, "GOROOT="+t.TempDir()) }},
		{"an empty listing", module, func(c *memoCase) { c.out = func() []byte { return nil } }},
		{"a cgo include folder outside the modules", cgo("// #cgo CFLAGS: -I/usr/local/include\n"), func(c *memoCase) { c.call.Content = true }},
		{"a cgo include folder above the module", cgo("// #cgo CFLAGS: -I${SRCDIR}/../../include\n"), func(c *memoCase) { c.call.Content = true }},
		{"a cgo library folder outside the modules", cgo("/*\n#cgo linux LDFLAGS: -L /opt/lib -lx\n*/\n"), func(c *memoCase) { c.call.Content = true }},
		{"cgo pkg-config", cgo("// #cgo pkg-config: libx\n"), func(c *memoCase) { c.call.Content = true }},
		{"a cgo flag the memo cannot read", cgo("// #cgo CFLAGS: -fplugin=/opt/x.so\n"), func(c *memoCase) { c.call.Content = true }},
		{"an include folder in CGO_CFLAGS", module, func(c *memoCase) {
			c.call.Content = true
			c.call.Environ = append(c.call.Environ, "CGO_CFLAGS=-O2 -I/opt/include")
		}},
		{"CPATH", module, func(c *memoCase) {
			c.call.Content = true
			c.call.Environ = append(c.call.Environ, "CPATH=/opt/include")
		}},
		{"a folder linked from outside the modules", module, func(c *memoCase) {
			c.call.Content = true
			if err := os.Symlink(t.TempDir(), filepath.Join(c.dir, "a/include")); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newMemoCase(t, tc.files)
			c.t = t
			tc.setup(c)
			c.neverKept(tc.name)
		})
	}
}

func TestCgoFoldersInsideTheModulesAreKept(t *testing.T) {
	files := map[string]string{"go.mod": module["go.mod"], "m.go": module["m.go"],
		"a/a.go":       "package a\n\n/*\n#cgo CFLAGS: -O2 -Wall -I${SRCDIR}/../include -I. -Imissing -DX=1\n#cgo darwin LDFLAGS: -framework Metal -lm\n#include \"x.h\"\n*/\nimport \"C\"\n",
		"include/x.h":  "#define X 1\n",
		"b/b.go":       "package b\n\n// #cgo pkg-config: unused\nimport \"C\"\n",
		"a/.build/x.h": "#define Y 1\n"}
	c := newMemoCase(t, files)
	c.call.Content = true
	c.call.Environ = append(c.call.Environ, "CGO_CFLAGS=-O2 -g")
	c.out = func() []byte {
		line, _ := json.Marshal(map[string]string{"Dir": filepath.Join(c.dir, "a")})
		return line
	}
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	writeFile(t, filepath.Join(c.dir, "include/x.h"), "#define X 22\n")
	c.settle()
	c.wantRuns(2, "an edited header in the include folder")
	writeFile(t, filepath.Join(c.dir, "a/.build/x.h"), "#define Y 22\n")
	c.settle()
	c.wantRuns(3, "an edited file in a dot folder")
	writeFile(t, filepath.Join(c.dir, "a/missing/x.h"), "#define Z 1\n")
	c.settle()
	c.wantRuns(4, "an include folder that appears")
}

func TestAPackageOfAnotherMainModuleRunsListAgain(t *testing.T) {
	layouts := map[string]map[string]string{
		"a workspace module": {
			"go.work":  "go 1.22\n\nuse (\n\t./m\n\t./n\n)\n",
			"m/go.mod": "module example.com/m\n\ngo 1.22\n",
			"m/m.go":   "package m\n",
			"n/go.mod": "module example.com/n\n\ngo 1.22\n",
		},
		"a replaced module": {
			"m/go.mod": "module example.com/m\n\ngo 1.22\n\nrequire example.com/n v0.0.0\n\nreplace example.com/n => ../n\n",
			"m/m.go":   "package m\n",
			"n/go.mod": "module example.com/n\n\ngo 1.22\n",
		},
	}
	for name, files := range layouts {
		t.Run(name, func(t *testing.T) {
			c := newMemoCase(t, files)
			c.t = t
			c.call.Dir = filepath.Join(c.dir, "m")
			c.out = func() []byte {
				line, _ := json.Marshal(map[string]string{"Dir": filepath.Join(c.dir, "m")})
				return line
			}
			c.wantRuns(1, "cold")
			c.wantRuns(1, "no edit")
			writeFile(t, filepath.Join(c.dir, "n/p/p.go"), "package p\n")
			c.settle()
			c.wantRuns(2, "a first package in "+name)
			c.wantRuns(2, "no edit")
		})
	}
}

func TestAListingOfToolchainPackagesStillNeedsASettledTree(t *testing.T) {
	c := newMemoCase(t, module)
	fmtDir := filepath.Join(goEnv(t, "GOROOT"), "src", "fmt")
	c.out = func() []byte {
		line, _ := json.Marshal(map[string]string{"Dir": fmtDir})
		return line
	}
	c.clock = time.Now()
	c.wantRuns(1, "a fresh tree")
	c.wantRuns(2, "a tree that may have changed while go ran")
	c.settle()
	c.wantRuns(3, "settled")
	c.wantRuns(3, "no edit")
	writeFile(t, filepath.Join(c.dir, "b/b.go"), "package b\n")
	c.settle()
	c.wantRuns(4, "a first package next to a listing of toolchain packages")
}

func TestAKeptOutputIsReadOnlyFromASettledTree(t *testing.T) {
	c := newMemoCase(t, module)
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	writeFile(t, filepath.Join(c.dir, "a/a.go"), "//go:build !never\n\npackage a\n\nfunc A() int { return 22 }\n")
	c.clock = time.Now()
	c.wantRuns(2, "a file written inside the racy window")
	c.wantRuns(3, "the same file, still inside the racy window")
	c.settle()
	c.wantRuns(3, "settled, with the header the kept output was listed from")
}

func TestAMissingModuleCacheFolderRunsAgain(t *testing.T) {
	c := newMemoCase(t, module)
	modCache := t.TempDir()
	dep := filepath.Join(modCache, "example.com", "x@v1.0.0")
	writeFile(t, filepath.Join(dep, "x.go"), "package x\n")
	c.call.Environ = append(c.call.Environ, "GOMODCACHE="+modCache, "GOFLAGS=-mod=mod")
	c.out = func() []byte {
		a, _ := json.Marshal(map[string]any{"Dir": filepath.Join(c.dir, "a")})
		x, _ := json.Marshal(map[string]any{"Dir": dep, "Module": map[string]string{"Dir": dep}})
		return append(a, x...)
	}
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	if err := os.RemoveAll(dep); err != nil {
		t.Fatal(err)
	}
	c.wantRuns(2, "a module removed from the module cache")
}

func TestAKeptOutputNamingATruncatedBuildFileRunsAgain(t *testing.T) {
	c := newMemoCase(t, module)
	export := filepath.Join(t.TempDir(), "a-d")
	writeFile(t, export, "!<arch>\nexport data\n")
	c.out = func() []byte {
		line, _ := json.Marshal(map[string]any{"Dir": filepath.Join(c.dir, "a"), "Export": export})
		return line
	}
	c.call.Content = true
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	if err := os.Truncate(export, 4); err != nil {
		t.Fatal(err)
	}
	c.wantRuns(2, "a truncated export archive")
}

func TestACompileCommandReadsEveryFolder(t *testing.T) {
	files := map[string]string{"go.mod": module["go.mod"], "m.go": module["m.go"],
		"a/a.go":              "package a\n\nimport \"embed\"\n\n//go:embed all:static\nvar FS embed.FS\n",
		"a/static/.well/x.js": "x\n",
		".config/x.h":         "#define X 1\n",
		"shared/y.h":          "#define Y 1\n"}
	c := newMemoCase(t, files)
	if err := os.Symlink(filepath.Join(c.dir, "shared"), filepath.Join(c.dir, "a/shared")); err != nil {
		t.Fatal(err)
	}
	c.call.Content = true
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	for i, name := range []string{"a/static/.well/x.js", ".config/x.h", "shared/y.h"} {
		writeFile(t, filepath.Join(c.dir, name), "edited\n")
		c.settle()
		c.wantRuns(i+2, "an edited "+name)
	}
	if err := os.Remove(filepath.Join(c.dir, "a/shared")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(c.dir, ".config"), filepath.Join(c.dir, "a/shared")); err != nil {
		t.Fatal(err)
	}
	c.settle()
	c.wantRuns(5, "a link that names another folder")
}

func TestAnEditedModuleCacheFileRunsAgain(t *testing.T) {
	c := newMemoCase(t, module)
	modCache := t.TempDir()
	dep := filepath.Join(modCache, "example.com", "x@v1.0.0")
	writeFile(t, filepath.Join(dep, "x.go"), "//go:build !never\n\npackage x\n")
	c.call.Environ = append(c.call.Environ, "GOMODCACHE="+modCache, "GOFLAGS=-mod=mod")
	c.out = func() []byte {
		a, _ := json.Marshal(map[string]any{"Dir": filepath.Join(c.dir, "a")})
		x, _ := json.Marshal(map[string]any{"Dir": dep, "Module": map[string]string{"Dir": dep}})
		return append(a, x...)
	}
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	writeFile(t, filepath.Join(dep, "x.go"), "//go:build never\n\npackage x\n")
	c.settle()
	c.wantRuns(2, "a build tag edited in place in the module cache")
	writeFile(t, filepath.Join(dep, "y.go"), "package x\n")
	c.settle()
	c.wantRuns(3, "a file added to a module cache folder")
}
