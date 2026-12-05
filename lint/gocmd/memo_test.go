package gocmd_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
	c.memo = &gocmd.Memo{Files: store, EnvDir: filepath.Join(cacheDir, "load"), Now: now}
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
	"a/a_test.go": "package a\n",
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
		{"a new assembly file", func(c *memoCase) { writeFile(t, filepath.Join(c.dir, "a/a_amd64.s"), "\n") }},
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
