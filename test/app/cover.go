package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
)

func (m measured) coverMode(race bool) string {
	switch {
	case m.covermode != "":
		return m.covermode
	case race:
		return "atomic"
	}
	return "set"
}

func raceIn(goflags string) bool {
	race := false
	for f := range strings.FieldsSeq(goflags) {
		name, val, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if name == "race" {
			race = val == "" || val == "true"
		}
	}
	return race
}

func (m measured) outputAbs() string {
	switch {
	case m.outputdir == "":
		return m.workDir
	case filepath.IsAbs(m.outputdir):
		return m.outputdir
	}
	return filepath.Join(m.workDir, m.outputdir)
}

func (m measured) coverprofilePath() string {
	if filepath.IsAbs(m.coverprofile) {
		return m.coverprofile
	}
	return filepath.Join(m.outputAbs(), m.coverprofile)
}

func (m measured) coverRun(bin string) (args, env []string, profile string) {
	if !m.cover {
		return nil, nil, ""
	}
	dir := bin + ".gocoverdir"
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, nil, ""
	}
	if m.coverSet != nil && m.coverSet.file != nil {
		if src, err := m.coverSet.file(); err == nil {
			if b, err := os.ReadFile(src); err == nil {
				_ = os.WriteFile(filepath.Join(dir, "metafiles.txt"), b, 0o600)
			}
		}
	}
	args = []string{"-test.gocoverdir=" + dir}
	if m.coverprofile != "" {
		profile = bin + ".coverprofile"
		args = append(args, "-test.coverprofile="+profile)
	}
	return args, []string{"GOCOVERDIR=" + dir}, profile
}

func commandEnv(env ...[]string) []string {
	var extra []string
	for _, e := range env {
		extra = append(extra, e...)
	}
	if len(extra) == 0 {
		return nil
	}
	return append(os.Environ(), extra...)
}

func readProfile(path string) []byte {
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}

type coverScan struct {
	line  []byte
	found string
	done  bool
}

func (c *coverScan) Write(b []byte) (int, error) {
	if c.done {
		return len(b), nil
	}
	c.line = append(c.line, b...)
	for {
		i := bytes.IndexByte(c.line, '\n')
		if i < 0 {
			return len(b), nil
		}
		if _, rest, ok := bytes.Cut(c.line[:i], []byte("coverage: ")); ok {
			c.found, c.done, c.line = string(rest), true, nil
			return len(b), nil
		}
		c.line = c.line[i+1:]
	}
}

func (c *coverScan) suffix() string {
	if !c.done {
		return ""
	}
	return "\tcoverage: " + c.found
}

func coverSuffix(rf goFlags, c *coverScan) string {
	if !rf.cover {
		return ""
	}
	return c.suffix()
}

func coverageOf(stream []byte) string {
	var c coverScan
	for _, e := range events(stream) {
		_, _ = c.Write([]byte(e.Output))
	}
	return c.suffix()
}

type profileMerge struct {
	mu     sync.Mutex
	path   string
	header string
	body   bytes.Buffer
}

func newProfileMerge(path, mode string) (*profileMerge, error) {
	header := "mode: " + mode + "\n"
	if err := os.WriteFile(path, []byte(header), 0o666); err != nil {
		return nil, err
	}
	return &profileMerge{path: path, header: header}, nil
}

func (m *profileMerge) add(w io.Writer, pkg string, frag []byte) {
	if m == nil || len(frag) == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	body, ok := bytes.CutPrefix(frag, []byte(m.header))
	if !ok {
		head, _, _ := bytes.Cut(frag, []byte("\n"))
		fmt.Fprintf(w, "test wrote malformed coverage profile for %s: header %q, expected %q\n", pkg, string(head)+"\n", m.header)
		return
	}
	m.body.Write(body)
}

func (m *profileMerge) close(w io.Writer) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := os.WriteFile(m.path, append([]byte(m.header), m.body.Bytes()...), 0o666); err != nil {
		fmt.Fprintf(w, "saving coverage profile: %v\n", err)
	}
}

type coverTools struct {
	cover, covdata func() (string, error)
}

func newCoverTools(ctx context.Context) coverTools {
	tool := func(name string) func() (string, error) {
		return sync.OnceValues(func() (string, error) {
			out, err := exec.CommandContext(ctx, "go", "tool", "-n", name).Output()
			return strings.TrimSpace(string(out)), err
		})
	}
	return coverTools{cover: tool("cover"), covdata: tool("covdata")}
}

type coverPkgConfig struct {
	OutConfig    string
	PkgPath      string
	PkgName      string
	Granularity  string
	ModulePath   string
	Local        bool
	EmitMetaFile string
}

func metaFileName(importPath string) string {
	sum := sha256.Sum256([]byte(importPath))
	return fmt.Sprintf("covmeta.%x", sum)
}

func coverMeta(ctx context.Context, tools coverTools, p *load.Package, mode, dir string) (string, error) {
	cover, err := tools.cover()
	if err != nil {
		return "", err
	}
	var in, out []string
	out = append(out, filepath.Join(dir, "covervars.go"))
	for _, f := range append(append([]string(nil), p.GoFiles...), p.CgoFiles...) {
		in = append(in, filepath.Join(p.Dir, f))
		out = append(out, filepath.Join(dir, strings.TrimSuffix(f, ".go")+".cover.go"))
	}
	if len(in) == 0 {
		return "", nil
	}
	meta := filepath.Join(dir, metaFileName(p.ImportPath))
	cfg := coverPkgConfig{OutConfig: filepath.Join(dir, "coveragecfg"), PkgPath: p.ImportPath, PkgName: p.Name, Granularity: "perblock", EmitMetaFile: meta}
	if p.Module != nil {
		cfg.ModulePath = p.Module.Path
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return "", err
	}
	pkgcfg, list := filepath.Join(dir, "pkgcfg.txt"), filepath.Join(dir, "coveroutfiles.txt")
	if err := os.WriteFile(pkgcfg, append(data, '\n'), 0o600); err != nil {
		return "", err
	}
	if err := os.WriteFile(list, []byte(strings.Join(out, "\n")+"\n"), 0o600); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(p.ImportPath))
	args := append([]string{"-pkgcfg", pkgcfg, "-mode", mode, "-var", fmt.Sprintf("goCover_%x_", sum[:6]), "-outfilelist", list}, in...)
	cmd := exec.CommandContext(ctx, cover, args...)
	cmd.Dir = dir
	if msg, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%s%w", msg, err)
	}
	st, err := os.Stat(meta)
	if err != nil {
		return "", err
	}
	if st.Size() == 0 {
		return "", nil
	}
	return meta, nil
}

func noTestCoverage(ctx context.Context, tools coverTools, p *load.Package, mode string, profile, asJSON bool) outcome {
	start := time.Now()
	dir, err := os.MkdirTemp("", "vxtest-cover-")
	if err != nil {
		return coverFailed(p.ImportPath, err)
	}
	defer os.RemoveAll(dir)
	meta, err := coverMeta(ctx, tools, p, mode, dir)
	switch {
	case err != nil:
		return coverFailed(p.ImportPath, err)
	case meta == "":
		return noTestFiles(p.ImportPath, asJSON)
	}
	covdata, err := tools.covdata()
	if err != nil {
		return coverFailed(p.ImportPath, err)
	}
	percent, err := exec.CommandContext(ctx, covdata, "percent", "-i", dir).Output()
	if err != nil {
		return coverFailed(p.ImportPath, err)
	}
	r := outcome{summary: strings.TrimSuffix(string(percent), "\n")}
	if profile {
		frag := filepath.Join(dir, "coverprofile")
		if out, err := exec.CommandContext(ctx, covdata, "textfmt", "-i", dir, "-o", frag).CombinedOutput(); err != nil {
			return coverFailed(p.ImportPath, fmt.Errorf("%s%w", out, err))
		}
		r.profile = readProfile(frag)
	}
	if asJSON {
		r.output = passEvents(p.ImportPath, string(percent), start)
	}
	return r
}

func passEvents(pkg, out string, start time.Time) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	_ = enc.Encode(event{Time: start, Action: "start", Package: pkg})
	_ = enc.Encode(event{Time: time.Now(), Action: "output", Package: pkg, Output: out})
	_ = enc.Encode(struct {
		Time    time.Time
		Action  string
		Package string
		Elapsed float64
	}{time.Now(), "pass", pkg, time.Since(start).Round(time.Millisecond).Seconds()})
	return b.Bytes()
}

func coverFailed(pkg string, err error) outcome {
	return outcome{output: outputEvent(pkg, fmt.Sprintf("vxtest: coverage: %v\n", err)), summary: "FAIL\t" + pkg + " [build failed]", failed: true}
}

type coverSet struct {
	selected []*load.Package
	bare     []*load.Package
	byPath   map[string]*load.Package
	unused   []string
	key      string
	file     func() (string, error)
	dir      string
}

func coverMatcher(pattern, cwd string) func(*load.Package) bool {
	switch {
	case pattern == "." || pattern == ".." || strings.HasPrefix(pattern, "./") || strings.HasPrefix(pattern, "../"):
		dir, rest := pattern, ""
		if i := strings.Index(pattern, "..."); i >= 0 {
			j := strings.LastIndex(pattern[:i], "/")
			dir, rest = pattern[:j], pattern[j+1:]
		}
		dir = filepath.Join(cwd, dir)
		if rest == "" {
			return func(p *load.Package) bool { return p.Dir == dir }
		}
		match := matchPattern(rest)
		return func(p *load.Package) bool {
			rel, err := filepath.Rel(dir, p.Dir)
			if err != nil {
				return false
			}
			rel = filepath.ToSlash(rel)
			return rel != ".." && !strings.HasPrefix(rel, "../") && match(rel)
		}
	case pattern == "all":
		return func(*load.Package) bool { return true }
	case pattern == "std":
		return func(p *load.Package) bool { return p.Standard }
	case pattern == "cmd":
		return func(p *load.Package) bool { return p.Standard && strings.HasPrefix(p.ImportPath, "cmd/") }
	}
	match := matchPattern(pattern)
	return func(p *load.Package) bool { return match(p.ImportPath) }
}

func matchPattern(pattern string) func(string) bool {
	re := regexp.QuoteMeta(pattern)
	if strings.HasSuffix(re, `/\.\.\.`) {
		re = strings.TrimSuffix(re, `/\.\.\.`) + `(/\.\.\.)?`
	}
	reg := regexp.MustCompile(`^` + strings.ReplaceAll(re, `\.\.\.`, `.*`) + `$`)
	return reg.MatchString
}

func importable(all []*load.Package) map[string]*load.Package {
	byPath := map[string]*load.Package{}
	for _, p := range all {
		if p.ForTest == "" && !strings.HasSuffix(p.ImportPath, ".test") {
			byPath[p.ImportPath] = p
		}
	}
	return byPath
}

func walkTestPackages(roots []*load.Package, byPath map[string]*load.Package, seen map[*load.Package]bool, visit func(*load.Package)) {
	var walk func(*load.Package)
	walk = func(p *load.Package) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		for _, q := range p.Imported {
			walk(q)
		}
		visit(p)
	}
	for _, r := range roots {
		walk(r)
		for _, path := range slices.Concat(r.TestImports, r.XTestImports) {
			walk(byPath[path])
		}
	}
}

func testPackageList(roots, all []*load.Package) []*load.Package {
	var out []*load.Package
	walkTestPackages(roots, importable(all), map[*load.Package]bool{}, func(p *load.Package) { out = append(out, p) })
	return out
}

func selectCoverPkgs(patterns []string, cwd, mode string, roots, all []*load.Package) *coverSet {
	match := make([]func(*load.Package) bool, len(patterns))
	for i, p := range patterns {
		match[i] = coverMatcher(p, cwd)
	}
	matched := make([]bool, len(patterns))
	set := &coverSet{}
	for _, p := range testPackageList(roots, all) {
		hit := false
		for i, m := range match {
			if m(p) {
				matched[i], hit = true, true
			}
		}
		switch {
		case !hit, p.ImportPath == "unsafe", len(p.GoFiles)+len(p.CgoFiles) == 0:
		case mode == "atomic" && p.Standard && (p.ImportPath == "sync/atomic" || p.ImportPath == "internal/runtime/atomic"):
		default:
			set.selected = append(set.selected, p)
			if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 && p.Err == nil {
				set.bare = append(set.bare, p)
			}
		}
	}
	for i, ok := range matched {
		if !ok {
			set.unused = append(set.unused, patterns[i])
		}
	}
	if len(set.selected) > 0 {
		set.key = set.salt()
		set.byPath = importable(all)
	}
	return set
}

func (s *coverSet) anchors(batch []*load.Package) []*load.Package {
	if s == nil || len(s.bare) == 0 {
		return nil
	}
	reach := map[*load.Package]bool{}
	walkTestPackages(batch, s.byPath, reach, func(*load.Package) {})
	var out []*load.Package
	for _, p := range s.bare {
		if !reach[p] {
			out = append(out, p)
			walkTestPackages([]*load.Package{p}, s.byPath, reach, func(*load.Package) {})
		}
	}
	return out
}

func (s *coverSet) has(path string) bool {
	return s != nil && slices.ContainsFunc(s.selected, func(p *load.Package) bool { return p.ImportPath == path })
}

func (s *coverSet) salt() string {
	h := sha256.New()
	for _, p := range s.selected {
		fmt.Fprintf(h, "%s\x00", p.ImportPath)
		for _, f := range slices.Concat(p.GoFiles, p.CgoFiles) {
			b, err := os.ReadFile(filepath.Join(p.Dir, f))
			fmt.Fprintf(h, "%s\x00%d\x00%v\x00", f, len(b), err)
			h.Write(b)
		}
	}
	return fmt.Sprintf("coverpkg-src=%x", h.Sum(nil))
}

type metaFileCollection struct {
	ImportPaths       []string
	MetaFileFragments []string
}

func (s *coverSet) prepare(ctx context.Context, tools coverTools, mode string) {
	s.file = sync.OnceValues(func() (string, error) {
		dir, err := os.MkdirTemp("", "vxtest-coverpkg-")
		if err != nil {
			return "", err
		}
		s.dir = dir
		metas := make([]string, len(s.selected))
		errs := make([]error, len(s.selected))
		var wg sync.WaitGroup
		slots := make(chan struct{}, runtime.GOMAXPROCS(0))
		for i, p := range s.selected {
			sub := filepath.Join(dir, strconv.Itoa(i))
			wg.Go(func() {
				slots <- struct{}{}
				defer func() { <-slots }()
				if errs[i] = os.Mkdir(sub, 0o750); errs[i] == nil {
					metas[i], errs[i] = coverMeta(ctx, tools, p, mode, sub)
				}
			})
		}
		wg.Wait()
		var c metaFileCollection
		for i, p := range s.selected {
			if errs[i] != nil {
				return "", errs[i]
			}
			if metas[i] != "" {
				c.ImportPaths = append(c.ImportPaths, p.ImportPath)
				c.MetaFileFragments = append(c.MetaFileFragments, metas[i])
			}
		}
		data, err := json.Marshal(c)
		if err != nil {
			return "", err
		}
		path := filepath.Join(dir, "metafiles.txt")
		return path, os.WriteFile(path, append(data, '\n'), 0o600)
	})
}

func (s *coverSet) close() {
	if s != nil && s.dir != "" {
		os.RemoveAll(s.dir)
	}
}
