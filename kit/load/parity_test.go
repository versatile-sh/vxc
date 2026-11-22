//go:build parity

package load_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

const listFields = "ImportPath,Name,Dir,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles,EmbedFiles,Imports,Module,ForTest,DepOnly,Standard,Error"

type listed struct {
	ImportPath, Name, Dir, ForTest                                    string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles, EmbedFiles, Imports []string
	DepOnly, Standard                                                 bool
	Module                                                            *struct{ Path, Version string }
	Error                                                             *struct{ Err string }
}

var builds = map[string][]string{
	"default": nil,
	"windows": {"GOOS=windows"},
	"tag":     {"GOFLAGS=-tags=withdeploy,providerless,integration"},
}

func TestCorpusMatchesGoList(t *testing.T) {
	corpus := os.Getenv("VX_LOAD_CORPUS")
	if corpus == "" {
		t.Skip("VX_LOAD_CORPUS is the directory holding cobra, etcd, prometheus, hugo and kubernetes")
	}
	only := os.Getenv("VX_LOAD_ONLY")
	for _, name := range []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"} {
		for _, b := range []string{"default", "windows", "tag"} {
			if only != "" && !strings.Contains(only, name+"."+b) && only != name {
				continue
			}
			t.Run(name+"/"+b, func(t *testing.T) {
				dir := filepath.Join(corpus, name)
				env := append(os.Environ(), append([]string{"GOPROXY=off"}, builds[b]...)...)
				want := goList(t, dir, env)
				cache := t.TempDir()
				_ = ourLoad(t, dir, env, cache)
				got := ourLoad(t, dir, env, cache)
				diffs := append(compare(want, ourLoad(t, dir, env, "")), compare(want, got)...)
				for i, d := range diffs {
					if i == 20 {
						t.Errorf("... %d more", len(diffs)-20)
						break
					}
					t.Error(d)
				}
				t.Logf("%s %s: go list %d packages, load %d packages, %d differences", name, b, len(want), len(got), len(diffs))
			})
		}
	}
}

func goList(t *testing.T, dir string, env []string) map[string]listed {
	t.Helper()
	cmd := exec.Command("go", "list", "-e", "-deps", "-test", "-json="+listFields, "./...")
	cmd.Dir, cmd.Env = dir, env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v: %s", err, stderr.String())
	}
	out := map[string]listed{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var p listed
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return out
		} else if err != nil {
			t.Fatal(err)
		}
		out[p.ImportPath] = p
	}
}

func ourLoad(t *testing.T, dir string, env []string, cache string) map[string]listed {
	t.Helper()
	cmd := exec.Command("go", "env", "-json")
	cmd.Dir, cmd.Env = dir, env
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	goEnv := map[string]string{}
	if err := json.Unmarshal(raw, &goEnv); err != nil {
		t.Fatal(err)
	}
	cfg := load.FromGoEnv(goEnv, dir)
	cfg.Tests, cfg.CacheDir = true, cache
	res, err := load.Load(cfg, "./...")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]listed{}
	for _, p := range res.Packages {
		l := listed{
			ImportPath: p.ImportPath, Name: p.Name, Dir: p.Dir, ForTest: p.ForTest, GoFiles: p.GoFiles, CgoFiles: p.CgoFiles,
			TestGoFiles: p.TestGoFiles, XTestGoFiles: p.XTestGoFiles, EmbedFiles: p.EmbedFiles, Imports: p.Imports,
			DepOnly: p.DepOnly, Standard: p.Standard,
		}
		if p.Module != nil {
			l.Module = &struct{ Path, Version string }{p.Module.Path, p.Module.Version}
		}
		if p.Err != nil {
			l.Error = &struct{ Err string }{p.Err.Error()}
		}
		if _, dup := out[p.ImportPath]; dup {
			t.Errorf("%s listed twice", p.ImportPath)
		}
		out[p.ImportPath] = l
	}
	return out
}

func compare(want, got map[string]listed) []string {
	var diffs []string
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			diffs = append(diffs, "extra package "+k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		w := want[k]
		g, ok := got[k]
		if !ok {
			diffs = append(diffs, "missing package "+k)
			continue
		}
		field := func(name string, a, b any) {
			if fmt.Sprint(a) != fmt.Sprint(b) {
				diffs = append(diffs, fmt.Sprintf("%s %s: go list %v, load %v", k, name, a, b))
			}
		}
		field("Name", w.Name, g.Name)
		field("Dir", w.Dir, g.Dir)
		field("ForTest", w.ForTest, g.ForTest)
		if !strings.HasSuffix(k, ".test") {
			field("GoFiles", w.GoFiles, g.GoFiles)
		}
		field("CgoFiles", w.CgoFiles, g.CgoFiles)
		field("TestGoFiles", w.TestGoFiles, g.TestGoFiles)
		field("XTestGoFiles", w.XTestGoFiles, g.XTestGoFiles)
		field("EmbedFiles", w.EmbedFiles, g.EmbedFiles)
		field("Imports", w.Imports, g.Imports)
		field("DepOnly", w.DepOnly, g.DepOnly)
		field("Standard", w.Standard, g.Standard)
		field("Module", modString(w.Module), modString(g.Module))
		field("Error", w.Error != nil, g.Error != nil)
	}
	return diffs
}

func modString(m *struct{ Path, Version string }) string {
	if m == nil {
		return ""
	}
	return m.Path + "@" + m.Version
}

func BenchmarkLoad(b *testing.B) {
	corpus := os.Getenv("VX_LOAD_CORPUS")
	if corpus == "" {
		b.Skip("VX_LOAD_CORPUS is the directory holding the corpora")
	}
	for _, name := range strings.Split(os.Getenv("VX_LOAD_BENCH"), ",") {
		dir := filepath.Join(corpus, name)
		cmd := exec.Command("go", "env", "-json")
		cmd.Dir = dir
		raw, err := cmd.Output()
		if err != nil {
			b.Fatal(err)
		}
		goEnv := map[string]string{}
		if err := json.Unmarshal(raw, &goEnv); err != nil {
			b.Fatal(err)
		}
		cfg := load.FromGoEnv(goEnv, dir)
		cfg.Tests, cfg.CacheDir = true, os.Getenv("VX_LOAD_CACHE")
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if _, err := load.Load(cfg, "./..."); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
