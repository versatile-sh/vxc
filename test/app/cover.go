package app

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
	"github.com/versatile-sh/vxc/test/resultcache"
)

const storedProfile = 8 << 20

type coverRun struct {
	mu       sync.Mutex
	profile  *os.File
	mode     string
	selected []string
	meta     string
	metaSum  string
	work     string
	failed   atomic.Bool
	place    map[string]int
	parts    []string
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
	c := &coverRun{mode: rf.cover.mode, place: map[string]int{}, parts: make([]string, len(tested))}
	for i, p := range tested {
		c.place[p.ImportPath] = i
	}
	var err error
	if c.work, err = os.MkdirTemp(envFrom(ctx).tempDir(), "vxtest-cover-"); err != nil {
		return nil, err
	}
	if len(rf.cover.patterns) > 0 {
		if err := c.resolve(ctx, dir, rf.cover.patterns, linkedPackages(ld, tested)); err != nil {
			_ = c.close()
			return nil, err
		}
	}
	if path := profilePath(dir, rf.cover); path != "" {
		if c.profile, err = createIn(path); err != nil {
			_ = c.close()
			return nil, err
		}
		if _, err := fmt.Fprintf(c.profile, "mode: %s\n", c.mode); err != nil {
			_ = c.close()
			return nil, err
		}
	}
	return c, nil
}

var errCoverUnsupported = errors.New("coverage selection vxtest cannot instrument")

func (c *coverRun) resolve(ctx context.Context, dir string, patterns []string, linked map[string]*load.Package) error {
	cfg, env, err := goEnv(ctx, dir)
	if err != nil {
		return err
	}
	res, err := load.Load(cfg, patterns...)
	if err != nil {
		return fmt.Errorf("%w: %w", errCoverUnsupported, err)
	}
	var pkgs []build.CoverPackage
	for _, p := range withLinkedMatches(res.Roots, linked, dir, patterns) {
		if p.Err != nil || p.Module == nil || len(p.CgoFiles) > 0 || p.ForTest != "" || strings.HasSuffix(p.ImportPath, ".test") {
			return fmt.Errorf("%w: %s", errCoverUnsupported, p.ImportPath)
		}
		if linked[p.ImportPath] == nil {
			continue
		}
		c.selected = append(c.selected, p.ImportPath)
		pkgs = append(pkgs, build.CoverPackage{ImportPath: p.ImportPath, Name: p.Name, Dir: p.Dir, ModulePath: p.Module.Path, GoFiles: p.GoFiles})
	}
	if len(pkgs) == 0 {
		return fmt.Errorf("%w: no package matches %s", errCoverUnsupported, strings.Join(patterns, ","))
	}
	tools := filepath.Join(env["GOROOT"], "pkg", "tool", env["GOOS"]+"_"+env["GOARCH"])
	if c.meta, err = build.WriteCoverMeta(ctx, tools, build.ToolEnviron(environ(ctx), env), c.mode, filepath.Join(c.work, "meta"), pkgs); err != nil {
		return err
	}
	c.metaSum, err = build.CoverMetaSum(c.meta)
	return err
}

func linkedPackages(ld loaded, tested []*load.Package) map[string]*load.Package {
	out := map[string]*load.Package{}
	for _, p := range reachable(testMains(ld.res.Packages, tested)) {
		path, variant, _ := strings.Cut(p.ImportPath, " [")
		if out[path] == nil || variant == "" {
			out[path] = p
		}
	}
	return out
}

func withLinkedMatches(roots []*load.Package, linked map[string]*load.Package, dir string, patterns []string) []*load.Package {
	have := map[string]bool{}
	for _, p := range roots {
		have[p.ImportPath] = true
	}
	match := make([]func(*load.Package) bool, len(patterns))
	for i, pattern := range patterns {
		match[i] = packageMatcher(pattern, dir)
	}
	out := slices.Clone(roots)
	for _, path := range slices.Sorted(maps.Keys(linked)) {
		p := linked[path]
		if have[path] || p.ImportPath != path || strings.HasSuffix(path, ".test") || p.Standard || p.ForTest != "" || len(p.GoFiles)+len(p.CgoFiles) == 0 || !slices.ContainsFunc(match, func(m func(*load.Package) bool) bool { return m != nil && m(p) }) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func packageMatcher(pattern, dir string) func(*load.Package) bool {
	switch pattern {
	case "all", "std", "cmd", "tool", "work":
		return nil
	}
	if pattern == "." || pattern == ".." || strings.HasPrefix(pattern, "./") || strings.HasPrefix(pattern, "../") {
		base, rest := pattern, ""
		if i := strings.Index(pattern, "..."); i >= 0 {
			j := strings.LastIndex(pattern[:i], "/")
			base, rest = pattern[:j], pattern[j+1:]
		}
		base = filepath.Join(dir, base)
		if rest == "" {
			return func(p *load.Package) bool { return p.Dir == base }
		}
		re := wildcard(rest)
		return func(p *load.Package) bool {
			rel, err := filepath.Rel(base, p.Dir)
			rel = filepath.ToSlash(rel)
			return err == nil && rel != ".." && !strings.HasPrefix(rel, "../") && re.MatchString(rel)
		}
	}
	re := wildcard(pattern)
	return func(p *load.Package) bool { return re.MatchString(p.ImportPath) }
}

func wildcard(pattern string) *regexp.Regexp {
	expr := regexp.QuoteMeta(pattern)
	if strings.HasSuffix(expr, `/\.\.\.`) {
		expr = strings.TrimSuffix(expr, `/\.\.\.`) + `(/\.\.\.)?`
	}
	return regexp.MustCompile("^" + strings.ReplaceAll(expr, `\.\.\.`, ".*") + "$")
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

func (c *coverRun) merge(p *load.Package, s coverSession) (stored []byte, err error) {
	defer func() {
		if err != nil {
			c.failed.Store(true)
		}
	}()
	if c.profile == nil || s.profile == "" {
		return nil, nil
	}
	f, err := os.Open(s.profile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading coverage profile %s: %w", s.profile, err)
	}
	buf := make([]byte, len(c.head()))
	n, err := io.ReadFull(f, buf)
	if n == 0 {
		f.Close()
		return nil, nil
	}
	if err != nil || string(buf) != c.head() {
		f.Close()
		return nil, fmt.Errorf("test wrote malformed coverage profile %s: header %q, expected %q", s.profile, buf[:n], c.head())
	}
	stored = packProfile(f, buf)
	f.Close()
	part := c.part(p)
	if err := os.Rename(s.profile, part); err != nil {
		return nil, fmt.Errorf("saving coverage profile: %w", err)
	}
	c.hold(p, part)
	return stored, nil
}

func packProfile(f *os.File, head []byte) []byte {
	info, err := f.Stat()
	if err != nil || info.Size() > storedProfile {
		return nil
	}
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	if _, err := z.Write(head); err != nil {
		return nil
	}
	if _, err := io.Copy(z, f); err != nil || z.Close() != nil {
		return nil
	}
	return b.Bytes()
}

func (c *coverRun) head() string { return "mode: " + c.mode + "\n" }

func (c *coverRun) part(p *load.Package) string {
	return filepath.Join(c.work, "part-"+strconv.Itoa(c.place[p.ImportPath]))
}

func (c *coverRun) hold(p *load.Package, part string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.parts[c.place[p.ImportPath]] = part
}

func (c *coverRun) replay(store resultcache.Results, p *load.Package, r resultcache.Result) bool {
	if c.profile == nil {
		return true
	}
	packed, ok := store.Profile(r)
	if !ok {
		return false
	}
	z, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return false
	}
	text, err := io.ReadAll(z)
	if err != nil || !bytes.HasPrefix(text, []byte(c.head())) || os.WriteFile(c.part(p), text, 0o600) != nil {
		return false
	}
	c.hold(p, c.part(p))
	return true
}

func (c *coverRun) write() error {
	if c.profile == nil {
		return nil
	}
	head := int64(len(c.head()))
	info, err := c.profile.Stat()
	if err != nil {
		return err
	}
	var byGo []byte
	if info.Mode().IsRegular() {
		if _, err := c.profile.Seek(head, io.SeekStart); err != nil {
			return err
		}
		if byGo, err = io.ReadAll(c.profile); err != nil {
			return err
		}
		if _, err := c.profile.Seek(head, io.SeekStart); err != nil {
			return err
		}
	}
	for _, part := range c.parts {
		if part == "" {
			continue
		}
		if err := c.add(part, head); err != nil {
			return err
		}
	}
	_, err = c.profile.Write(byGo)
	return err
}

func (c *coverRun) add(part string, from int64) error {
	f, err := os.Open(filepath.Clean(part))
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return err
	}
	_, err = io.Copy(c.profile, f)
	return err
}

func (c *coverRun) close() error {
	err := c.write()
	if c.profile != nil {
		err = errors.Join(err, c.profile.Close())
	}
	if err != nil {
		c.failed.Store(true)
		err = fmt.Errorf("saving coverage profile: %w", err)
	}
	return errors.Join(err, os.RemoveAll(c.work))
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
