package gocmd_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func privateGoroot(t *testing.T) string {
	t.Helper()
	real := goEnv(t, "GOROOT")
	clone := filepath.Join(t.TempDir(), "go")
	err := filepath.WalkDir(real, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(real, p)
		if err != nil {
			return err
		}
		to := filepath.Join(clone, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(to, 0o750)
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(target, to)
		}
		if os.Link(p, to) == nil {
			return nil
		}
		data, err := os.ReadFile(filepath.Clean(p))
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(to, data, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
	userEnv := filepath.Join(t.TempDir(), "env")
	writeFile(t, userEnv, "")
	t.Setenv("PATH", filepath.Join(clone, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, name := range []string{"GOROOT", "GOFLAGS", "GOEXPERIMENT", "CGO_ENABLED", "GOTOOLCHAIN"} {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOENV", userEnv)
	return clone
}

func replaceFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	writeFile(t, path, body)
}

func goList(c *memoCase, args ...string) func() []byte {
	return func() []byte {
		cmd := exec.Command("go", args...)
		cmd.Dir, cmd.Env = c.dir, c.call.Environ
		out, err := cmd.Output()
		if err != nil {
			c.t.Fatal(err)
		}
		return out
	}
}

func TestTheShippedGoEnvOfTheToolchainIsPartOfTheKey(t *testing.T) {
	lines := []struct {
		name, line, file string
		content          bool
	}{
		{"GOFLAGS", "GOFLAGS=-tags=alpha", "alpha.go", false},
		{"GOEXPERIMENT", "GOEXPERIMENT=fieldtrack", "exp.go", false},
		{"CGO_ENABLED", "CGO_ENABLED=0", "nocgo.go", false},
		{"GOFLAGS of a compile command", "GOFLAGS=-tags=alpha", "alpha.go", true},
	}
	files := map[string]string{
		"go.mod":   module["go.mod"],
		"m.go":     "package m\n",
		"alpha.go": "//go:build alpha\n\npackage m\n",
		"exp.go":   "//go:build goexperiment.fieldtrack\n\npackage m\n",
		"nocgo.go": "//go:build !cgo\n\npackage m\n",
	}
	for _, l := range lines {
		t.Run(l.name, func(t *testing.T) {
			root := privateGoroot(t)
			c := newMemoCase(t, files)
			c.call.Environ, c.call.Content = os.Environ(), l.content
			c.out = goList(c, "list", "-e", "-json=Dir,GoFiles", "./...")
			c.wantRuns(1, "cold")
			if out := c.output(); c.runs != 1 || strings.Contains(string(out), l.file) {
				t.Fatalf("no edit: %d runs, output %s", c.runs, out)
			}
			shipped, err := os.ReadFile(filepath.Join(root, "go.env"))
			if err != nil {
				t.Fatal(err)
			}
			replaceFile(t, filepath.Join(root, "go.env"), string(shipped)+l.line+"\n")
			c.settle()
			if out := c.output(); c.runs != 2 || !strings.Contains(string(out), l.file) {
				t.Fatalf("%s in GOROOT/go.env: the go command ran %d times, want 2; output %s", l.line, c.runs, out)
			}
		})
	}
}

func TestCgoFlagsInTheShippedGoEnvAreFollowed(t *testing.T) {
	root := privateGoroot(t)
	c := newMemoCase(t, module)
	c.call.Environ, c.call.Content = os.Environ(), true
	c.wantRuns(1, "cold")
	c.wantRuns(1, "no edit")
	shipped, err := os.ReadFile(filepath.Join(root, "go.env"))
	if err != nil {
		t.Fatal(err)
	}
	replaceFile(t, filepath.Join(root, "go.env"), string(shipped)+"CGO_CFLAGS=-I"+t.TempDir()+"\n")
	c.settle()
	c.wantRuns(2, "a folder named by CGO_CFLAGS in GOROOT/go.env")
	c.wantRuns(3, "a folder named by CGO_CFLAGS in GOROOT/go.env, again")
}

func TestAnEditedToolchainPackageRunsListAgain(t *testing.T) {
	edits := []struct {
		name string
		edit func(root string)
	}{
		{"a new file in GOROOT/src/fmt", func(root string) {
			writeFile(t, filepath.Join(root, "src", "fmt", "zz_probe.go"), "package fmt\n\nvar ProbeExtra = 1\n")
		}},
		{"a build tag in GOROOT/src/fmt/errors.go", func(root string) {
			file := filepath.Join(root, "src", "fmt", "errors.go")
			data, err := os.ReadFile(filepath.Clean(file))
			if err != nil {
				t.Fatal(err)
			}
			replaceFile(t, file, "//go:build never\n\n"+string(data))
		}},
		{"another GOROOT/VERSION", func(root string) {
			replaceFile(t, filepath.Join(root, "VERSION"), "go1.99.0\n")
		}},
	}
	for _, e := range edits {
		t.Run(e.name, func(t *testing.T) {
			root := privateGoroot(t)
			c := newMemoCase(t, map[string]string{"go.mod": module["go.mod"], "m.go": "package m\n\nimport _ \"fmt\"\n"})
			c.call.Environ = os.Environ()
			c.out = goList(c, "list", "-e", "-deps", "-json=Dir,GoFiles", "./...")
			c.wantRuns(1, "cold")
			c.wantRuns(1, "no edit")
			e.edit(root)
			c.settle()
			c.wantRuns(2, e.name)
		})
	}
}
