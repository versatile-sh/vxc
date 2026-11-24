package conformance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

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

func patterns(s *Scenario) []string {
	if len(s.Args) > 0 {
		return s.Args
	}
	return []string{"./..."}
}

// KitLoad is the kit/load side, in process, tests on, loaded cold then warm through a fresh cache over backdated files;
// the warm listing is observed and must equal the cold one. A Load error is the error class.
func KitLoad(base []string) Side {
	return Side{
		Name:    "kit/load",
		Version: func(context.Context) (string, error) { return "kit/load (this checkout)", nil },
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			r, err := command(ctx, dir, Env(base, s), "go", "env", "-json")
			if err != nil || r.exit != 0 {
				return Observation{}, fmt.Errorf("go env: %w %s", err, r.stderr)
			}
			goEnv := map[string]string{}
			if err := json.Unmarshal(r.stdout, &goEnv); err != nil {
				return Observation{}, err
			}
			cfg := load.FromGoEnv(goEnv, dir)
			cfg.Tests = true
			return cachedLoad(cfg, patterns(s), dir, goEnv["GOROOT"])
		},
	}
}

func cachedLoad(cfg load.Config, patterns []string, dir, goroot string) (Observation, error) {
	var paths []string
	_ = filepath.WalkDir(dir, func(p string, _ fs.DirEntry, _ error) error {
		paths = append(paths, p)
		return nil
	})
	old := time.Unix(1_000_000_000, 0)
	for _, p := range paths {
		_ = os.Chtimes(p, old, old)
	}
	cache, err := os.MkdirTemp("", "vxc-conform-load-")
	if err != nil {
		return Observation{}, err
	}
	defer func() { _ = os.RemoveAll(cache) }()
	cfg.CacheDir = cache
	cold := loaded(cfg, patterns, dir, goroot)
	warm := loaded(cfg, patterns, dir, goroot)
	if cold.Class != warm.Class || cold.Reason != warm.Reason || !slices.Equal(cold.Lines, warm.Lines) {
		return Observation{}, fmt.Errorf("kit/load cache: the warm load differs from the cold one:\n%v\n%v", cold, warm)
	}
	return warm, nil
}

func loaded(cfg load.Config, patterns []string, dir, goroot string) Observation {
	res, err := load.Load(cfg, patterns...)
	if err != nil {
		return Observation{Class: Errored, Reason: err.Error()}
	}
	var all []listed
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
		all = append(all, l)
	}
	return packages(all, dir, goroot)
}

// GoList is the go list -e -deps -test -json side; a non-zero exit is the error class.
func GoList(base []string) Side {
	return Side{
		Name:    "go-list",
		Version: Pinned("go"),
		Run: func(ctx context.Context, dir string, s *Scenario) (Observation, error) {
			env := Env(base, s)
			r, err := command(ctx, dir, env, "go", "env", "GOROOT")
			if err != nil {
				return Observation{}, err
			}
			goroot := strings.TrimSpace(string(r.stdout))
			r, err = command(ctx, dir, env, "go", append([]string{"list", "-e", "-deps", "-test", "-json=" + listFields}, patterns(s)...)...)
			if err != nil {
				return Observation{}, err
			}
			if r.exit != 0 {
				return Observation{Class: Errored, Reason: strings.TrimSpace(string(r.stderr))}, nil
			}
			var all []listed
			dec := json.NewDecoder(bytes.NewReader(r.stdout))
			for {
				var p listed
				if err := dec.Decode(&p); errors.Is(err, io.EOF) {
					break
				} else if err != nil {
					return Observation{}, err
				}
				all = append(all, p)
			}
			return packages(all, dir, goroot), nil
		},
	}
}

func packages(all []listed, dir, goroot string) Observation {
	o := Observation{Class: Clean}
	for _, p := range all {
		var b strings.Builder
		fmt.Fprintf(&b, "%s name=%s dir=%s", p.ImportPath, p.Name, relDir(p.Dir, dir, goroot))
		if p.ForTest != "" {
			fmt.Fprintf(&b, " for-test=%s", p.ForTest)
		}
		if !strings.HasSuffix(p.ImportPath, ".test") {
			list(&b, "go", p.GoFiles)
		}
		list(&b, "cgo", p.CgoFiles)
		list(&b, "test", p.TestGoFiles)
		list(&b, "xtest", p.XTestGoFiles)
		list(&b, "embed", p.EmbedFiles)
		list(&b, "imports", p.Imports)
		if p.DepOnly {
			b.WriteString(" dep-only")
		}
		if p.Standard {
			b.WriteString(" standard")
		}
		if p.Module != nil {
			fmt.Fprintf(&b, " module=%s@%s", p.Module.Path, p.Module.Version)
		}
		if p.Error != nil {
			b.WriteString(" error")
			o.Class = Findings
		}
		o.Lines = append(o.Lines, b.String())
	}
	return o
}

func relDir(d, dir, goroot string) string {
	switch {
	case d == "":
		return ""
	case d == dir:
		return "."
	case goroot != "" && strings.HasPrefix(d, goroot+"/"):
		return "$GOROOT/" + strings.TrimPrefix(d, goroot+"/")
	}
	return d
}

func list(b *strings.Builder, key string, v []string) {
	if len(v) > 0 {
		fmt.Fprintf(b, " %s=%s", key, strings.Join(v, ","))
	}
}
