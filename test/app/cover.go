package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
)

type coverRun struct {
	mu       sync.Mutex
	profile  *os.File
	mode     string
	selected []string
	meta     string
	work     string
	failed   atomic.Bool
}

func profilePath(dir string, c coverFlags) string {
	if c.profile == "" {
		return ""
	}
	out := c.outdir
	if out != "" && !filepath.IsAbs(out) {
		out = filepath.Join(dir, out)
	}
	if out == "" {
		out = dir
	}
	if filepath.IsAbs(c.profile) {
		return c.profile
	}
	return filepath.Join(out, c.profile)
}

func startCover(ctx context.Context, dir string, rf *goFlags, ld loaded, tested []*load.Package) (*coverRun, error) {
	c := &coverRun{mode: rf.cover.mode}
	var err error
	if c.work, err = os.MkdirTemp(envFrom(ctx).tempDir(), "vxtest-cover-"); err != nil {
		return nil, err
	}
	if len(rf.cover.patterns) > 0 {
		if err := c.resolve(ctx, dir, rf.cover.patterns, linkedPaths(ld, tested)); err != nil {
			c.close()
			return nil, err
		}
	}
	if path := profilePath(dir, rf.cover); path != "" {
		if c.profile, err = createIn(path); err != nil {
			c.close()
			return nil, err
		}
		if _, err := fmt.Fprintf(c.profile, "mode: %s\n", c.mode); err != nil {
			c.close()
			return nil, err
		}
	}
	return c, nil
}

var errCoverUnsupported = errors.New("coverage selection vxtest cannot instrument")

func (c *coverRun) resolve(ctx context.Context, dir string, patterns []string, linked map[string]bool) error {
	cfg, env, err := goEnv(ctx, dir)
	if err != nil {
		return err
	}
	res, err := load.Load(cfg, patterns...)
	if err != nil {
		return fmt.Errorf("%w: %w", errCoverUnsupported, err)
	}
	var pkgs []build.CoverPackage
	for _, p := range res.Roots {
		if p.Err != nil || p.Module == nil || len(p.CgoFiles) > 0 || p.ForTest != "" || strings.HasSuffix(p.ImportPath, ".test") {
			return fmt.Errorf("%w: %s", errCoverUnsupported, p.ImportPath)
		}
		if !linked[p.ImportPath] {
			continue
		}
		c.selected = append(c.selected, p.ImportPath)
		pkgs = append(pkgs, build.CoverPackage{ImportPath: p.ImportPath, Name: p.Name, Dir: p.Dir, ModulePath: p.Module.Path, GoFiles: p.GoFiles})
	}
	if len(pkgs) == 0 {
		return fmt.Errorf("%w: no package matches %s", errCoverUnsupported, strings.Join(patterns, ","))
	}
	tools := filepath.Join(env["GOROOT"], "pkg", "tool", env["GOOS"]+"_"+env["GOARCH"])
	c.meta, err = build.WriteCoverMeta(ctx, tools, environ(ctx), c.mode, filepath.Join(c.work, "meta"), pkgs)
	return err
}

func linkedPaths(ld loaded, tested []*load.Package) map[string]bool {
	out := map[string]bool{}
	for _, p := range reachable(testMains(ld.res.Packages, tested)) {
		path, _, _ := strings.Cut(p.ImportPath, " [")
		out[path] = true
	}
	return out
}

func (c *coverRun) instrument(patterns []string) *build.Cover {
	return &build.Cover{Mode: c.mode, Patterns: patterns, Selected: c.selected}
}

type coverSession struct {
	dir, profile string
}

func (c *coverRun) session(p *load.Package) (coverSession, error) {
	dir, err := os.MkdirTemp(c.work, "run-")
	if err != nil {
		return coverSession{}, err
	}
	s := coverSession{dir: filepath.Join(dir, "gocoverdir")}
	if err := os.Mkdir(s.dir, 0o750); err != nil {
		return coverSession{}, err
	}
	if c.meta != "" {
		data, err := os.ReadFile(filepath.Join(c.meta, build.MetaFilesName))
		if err != nil {
			return coverSession{}, err
		}
		if err := writeIn(s.dir, build.MetaFilesName, data); err != nil {
			return coverSession{}, err
		}
	}
	if c.profile != nil {
		s.profile = filepath.Join(dir, "coverprofile")
	}
	return s, nil
}

func (s coverSession) args() []string {
	out := []string{"-test.gocoverdir=" + s.dir}
	if s.profile != "" {
		out = append(out, "-test.coverprofile="+s.profile)
	}
	return out
}

func (s coverSession) remove() {
	if s.dir != "" {
		os.RemoveAll(filepath.Dir(s.dir))
	}
}

func (c *coverRun) merge(s coverSession) (err error) {
	defer func() {
		if err != nil {
			c.failed.Store(true)
		}
	}()
	if c.profile == nil || s.profile == "" {
		return nil
	}
	f, err := os.Open(s.profile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading coverage profile %s: %w", s.profile, err)
	}
	defer f.Close()
	head := "mode: " + c.mode + "\n"
	buf := make([]byte, len(head))
	n, err := io.ReadFull(f, buf)
	if n == 0 {
		return nil
	}
	if err != nil || string(buf) != head {
		return fmt.Errorf("test wrote malformed coverage profile %s: header %q, expected %q", s.profile, buf[:n], head)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err = io.Copy(c.profile, f); err != nil {
		return fmt.Errorf("saving coverage profile: %w", err)
	}
	return nil
}

func (c *coverRun) close() {
	if c.profile != nil {
		c.profile.Close()
	}
	os.RemoveAll(c.work)
}

func hasBare(pkgs []*load.Package) bool {
	return slices.ContainsFunc(pkgs, func(p *load.Package) bool {
		return len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 && loadFailure(p) == nil
	})
}

func createIn(path string) (*os.File, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.Create(filepath.Base(path))
}

func writeIn(dir, name string, data []byte) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.WriteFile(name, data, 0o600)
}
