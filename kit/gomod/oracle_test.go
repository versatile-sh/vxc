package gomod_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/gomod"
)

type requireJSON struct {
	Path     string
	Version  string
	Indirect bool
}

type keyValueJSON struct {
	Key   string
	Value string
}

type pathJSON struct {
	Path string
}

type modJSON struct {
	Module    struct{ Path, Deprecated string }
	Go        string
	Toolchain string
	GoDebug   []keyValueJSON
	Require   []requireJSON
	Exclude   []gomod.Version
	Replace   []gomod.Replace
	Retract   []gomod.Retract
	Tool      []pathJSON
	Ignore    []pathJSON
}

type useJSON struct {
	DiskPath string
	ModPath  string
}

type workJSON struct {
	Go        string
	Toolchain string
	Godebug   []keyValueJSON
	Use       []useJSON
	Replace   []gomod.Replace
}

func modView(f *gomod.File) modJSON {
	var v modJSON
	if f.Module != nil {
		v.Module.Path, v.Module.Deprecated = f.Module.Path, f.Module.Deprecated
	}
	v.Go, v.Toolchain, v.Exclude, v.Replace, v.Retract = f.Go, f.Toolchain, f.Exclude, f.Replace, f.Retract
	for _, g := range f.Godebug {
		v.GoDebug = append(v.GoDebug, keyValueJSON(g))
	}
	for _, r := range f.Require {
		v.Require = append(v.Require, requireJSON{Path: r.Mod.Path, Version: r.Mod.Version, Indirect: r.Indirect})
	}
	for _, p := range f.Tool {
		v.Tool = append(v.Tool, pathJSON{Path: p})
	}
	for _, p := range f.Ignore {
		v.Ignore = append(v.Ignore, pathJSON{Path: p})
	}
	return v
}

func workView(w *gomod.Work) workJSON {
	v := workJSON{Go: w.Go, Toolchain: w.Toolchain, Replace: w.Replace}
	for _, g := range w.Godebug {
		v.Godebug = append(v.Godebug, keyValueJSON(g))
	}
	for _, p := range w.Use {
		v.Use = append(v.Use, useJSON{DiskPath: p})
	}
	return v
}

func TestCorpusMatchesTheGoCommand(t *testing.T) {
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("the go command is not installed: %v", err)
	}
	files, err := filepath.Glob(filepath.Join("testdata", "oracle", "*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no oracle corpus: %v", err)
	}
	for _, src := range files {
		t.Run(filepath.Base(src), func(t *testing.T) {
			data, err := os.ReadFile(src)
			if err != nil {
				t.Fatal(err)
			}
			kind, name := "mod", "go.mod"
			if filepath.Ext(src) == ".work" {
				kind, name = "work", "go.work"
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(gobin, kind, "edit", "-json", name)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off", "GOFLAGS=")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, goErr := cmd.Output()
			var exit *exec.ExitError
			if goErr != nil && !errors.As(goErr, &exit) {
				t.Fatal(goErr)
			}
			bad := strings.HasPrefix(filepath.Base(src), "bad-")
			var ours any
			var ourErr error
			if kind == "work" {
				var w *gomod.Work
				if w, ourErr = gomod.ParseWork(name, data); ourErr == nil {
					ours = workView(w)
				}
			} else {
				var f *gomod.File
				if f, ourErr = gomod.Parse(name, data); ourErr == nil {
					ours = modView(f)
				}
			}
			switch {
			case bad && (goErr == nil || ourErr == nil):
				t.Fatalf("a bad file must fail both: go %v, ours %v", goErr, ourErr)
			case bad:
				if !strings.Contains(stderr.String(), ourErr.Error()) {
					t.Errorf("go said:\n%s\nours:\n%s", stderr.String(), ourErr)
				}
				return
			case goErr != nil || ourErr != nil:
				t.Fatalf("go: %v %s; ours: %v", goErr, stderr.String(), ourErr)
			}
			var want any
			if kind == "work" {
				var v workJSON
				err = json.Unmarshal(out, &v)
				want = v
			} else {
				var v modJSON
				err = json.Unmarshal(out, &v)
				want = v
			}
			if err != nil {
				t.Fatalf("go %s edit -json: %v\n%s", kind, err, out)
			}
			if !reflect.DeepEqual(ours, want) {
				t.Errorf("ours:\n%+v\ngo %s edit -json:\n%+v", ours, kind, want)
			}
		})
	}
}
