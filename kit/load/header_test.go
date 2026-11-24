package load

import (
	"bytes"
	"fmt"
	"go/build"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeInfo struct {
	name string
	size int
}

func (f fakeInfo) Name() string       { return f.name }
func (f fakeInfo) Size() int64        { return int64(f.size) }
func (f fakeInfo) Mode() fs.FileMode  { return 0o644 }
func (f fakeInfo) ModTime() time.Time { return time.Time{} }
func (f fakeInfo) IsDir() bool        { return false }
func (f fakeInfo) Sys() any           { return nil }

var testContexts = map[string]func() build.Context{
	"linux": func() build.Context {
		c := build.Default
		c.GOOS, c.GOARCH, c.CgoEnabled, c.BuildTags = "linux", "amd64", true, nil
		return c
	},
	"windows-nocgo-tag": func() build.Context {
		c := build.Default
		c.GOOS, c.GOARCH, c.CgoEnabled, c.BuildTags = "windows", "arm64", false, []string{"integration", "withdeploy"}
		return c
	},
	"ios-releasetags": func() build.Context {
		c := build.Default
		c.GOOS, c.GOARCH, c.CgoEnabled, c.BuildTags = "ios", "arm64", true, []string{"foo"}
		c.ReleaseTags = []string{"go1.1", "go1.2", "go1.3"}
		return c
	},
}

func virtualPair(c build.Context, files map[string][]byte) (build.Context, *matcher, []os.DirEntry) {
	m := newMatcher(c)
	ref := c
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	var infos []fs.FileInfo
	var ents []os.DirEntry
	for _, n := range names {
		fi := fakeInfo{n, len(files[n])}
		infos = append(infos, fi)
		ents = append(ents, fs.FileInfoToDirEntry(fi))
	}
	ref.ReadDir = func(string) ([]fs.FileInfo, error) { return infos, nil }
	ref.OpenFile = func(p string) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(files[filepath.Base(p)])), nil
	}
	ref.IsDir = func(string) bool { return true }
	ref.HasSubdir = func(string, string) (string, bool) { return "", false }
	m.open = func(p string) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(files[filepath.Base(p)])), nil
	}
	return ref, m, ents
}

type stats struct{ files, declined, matched atomic.Int64 }

func compareDir(ref build.Context, m *matcher, dir string, ents []os.DirEntry, st *stats) error {
	d, ok := m.scanDir(dir, ents)
	bp, err := ref.ImportDir(dir, 0)
	if !ok {
		return nil
	}
	if err != nil {
		return fmt.Errorf("fast path accepted, go/build failed: %w", err)
	}
	if len(bp.CgoFiles) != 0 || len(bp.InvalidGoFiles) != 0 {
		return fmt.Errorf("fast path accepted cgo or invalid files %v %v", bp.CgoFiles, bp.InvalidGoFiles)
	}
	for _, f := range []struct {
		name      string
		want, got []string
	}{
		{"GoFiles", bp.GoFiles, d.goFiles}, {"TestGoFiles", bp.TestGoFiles, d.testFiles}, {"XTestGoFiles", bp.XTestGoFiles, d.xtestFiles},
		{"Imports", bp.Imports, d.imports}, {"TestImports", bp.TestImports, d.testImports}, {"XTestImports", bp.XTestImports, d.xtestImports},
		{"EmbedPatterns", bp.EmbedPatterns, d.embeds}, {"TestEmbedPatterns", bp.TestEmbedPatterns, d.testEmbeds},
		{"XTestEmbedPatterns", bp.XTestEmbedPatterns, d.xtestEmbeds},
	} {
		if !slices.Equal(f.want, f.got) {
			return fmt.Errorf("%s: go/build %q, fast %q", f.name, f.want, f.got)
		}
	}
	if bp.Name != d.name {
		return fmt.Errorf("Name: go/build %q, fast %q", bp.Name, d.name)
	}
	st.matched.Add(1)
	return nil
}

func compareFile(ref build.Context, m *matcher, name string, src []byte, st *stats) error {
	const dir = "/virtual"
	s := m.get()
	defer m.put(s)
	st.files.Add(1)
	want, werr := ref.MatchFile(dir, name)
	got, ok := false, true
	if name[0] != '_' && name[0] != '.' && m.goodName(name) {
		got, ok = m.file(s, dir+"/"+name)
	}
	if !ok {
		st.declined.Add(1)
		return nil
	}
	if werr != nil {
		return fmt.Errorf("fast path decided %v, MatchFile failed: %w", got, werr)
	}
	if got != want {
		return fmt.Errorf("match: go/build %v, fast %v", want, got)
	}
	return nil
}

func compareOne(c build.Context, name string, src []byte, st *stats) error {
	files := map[string][]byte{name: src}
	ref, m, ents := virtualPair(c, files)
	if m == nil {
		return fmt.Errorf("no matcher")
	}
	if err := compareFile(ref, m, name, src, st); err != nil {
		return err
	}
	return compareDir(ref, m, "/virtual", ents, st)
}

func goFilesUnder(roots ...string) []string {
	var out []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
				out = append(out, p)
			}
			return nil
		})
	}
	return out
}

func corpusRoots() []string {
	roots := []string{filepath.Join(build.Default.GOROOT, "src")}
	if dir := os.Getenv("VX_LOAD_CORPUS"); dir != "" {
		for _, c := range []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"} {
			roots = append(roots, filepath.Join(dir, c))
		}
	}
	return roots
}

func parallel(n int, items []string, fn func(string)) {
	var wg sync.WaitGroup
	ch := make(chan string)
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range ch {
				fn(it)
			}
		}()
	}
	for _, it := range items {
		ch <- it
	}
	close(ch)
	wg.Wait()
}

func TestHeaderMatchesGoBuildPerFile(t *testing.T) {
	files := goFilesUnder(corpusRoots()...)
	if testing.Short() {
		files = files[:min(len(files), 2000)]
	}
	for cname, mk := range testContexts {
		t.Run(cname, func(t *testing.T) {
			var st stats
			var mu sync.Mutex
			failures := 0
			parallel(4, files, func(p string) {
				src, err := os.ReadFile(p)
				if err != nil {
					return
				}
				if err := compareOne(mk(), filepath.Base(p), src, &st); err != nil {
					mu.Lock()
					defer mu.Unlock()
					if failures++; failures <= 20 {
						t.Errorf("%s: %v", p, err)
					}
				}
			})
			t.Logf("%d files, %d declined, %d matched and equal", st.files.Load(), st.declined.Load(), st.matched.Load())
		})
	}
}

func TestHeaderMatchesGoBuildPerDir(t *testing.T) {
	var dirs []string
	seen := map[string]bool{}
	for _, f := range goFilesUnder(corpusRoots()...) {
		if d := filepath.Dir(f); !seen[d] {
			seen[d] = true
			dirs = append(dirs, d)
		}
	}
	if testing.Short() {
		dirs = dirs[:min(len(dirs), 500)]
	}
	for cname, mk := range testContexts {
		t.Run(cname, func(t *testing.T) {
			var st stats
			var declined, total atomic.Int64
			var mu sync.Mutex
			failures := 0
			parallel(4, dirs, func(dir string) {
				c := mk()
				m := newMatcher(c)
				ents, err := os.ReadDir(dir)
				if err != nil {
					return
				}
				total.Add(1)
				if _, ok := m.scanDir(dir, ents); !ok {
					declined.Add(1)
				}
				if err := compareDir(c, m, dir, ents, &st); err != nil {
					mu.Lock()
					defer mu.Unlock()
					if failures++; failures <= 20 {
						t.Errorf("%s: %v", dir, err)
					}
				}
			})
			t.Logf("%d dirs, %d declined, %d accepted and equal", total.Load(), declined.Load(), st.matched.Load())
		})
	}
}

func TestKnownTablesMatchToolchain(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(build.Default.GOROOT, "src", "internal", "syslist", "syslist.go"))
	if testing.Short() || err != nil {
		t.Skip("toolchain sources are not installed")
	}
	got := map[string]map[string]bool{"KnownOS": knownOS, "UnixOS": unixOS, "KnownArch": knownArch}
	for name, table := range got {
		want := map[string]bool{}
		for _, line := range strings.Split(string(src[strings.Index(string(src), "var "+name):]), "\n")[1:] {
			if strings.HasPrefix(line, "}") {
				break
			}
			if k, _, ok := strings.Cut(strings.TrimSpace(line), ":"); ok {
				want[strings.Trim(k, `"`)] = true
			}
		}
		if len(want) == 0 {
			t.Fatalf("%s not found in syslist.go", name)
		}
		if !maps.Equal(want, table) {
			t.Errorf("%s: toolchain %v, table %v", name, want, table)
		}
	}
}

var headerSeeds = []string{
	"package a\n",
	"package a\n\nimport \"fmt\"\n\nfunc f() {}\n",
	"// Copyright\n\n//go:build linux && amd64\n\npackage a\n\nimport (\n\t\"fmt\"\n\t. \"os\"\n\t_ \"embed\"\n\tx \"strings\"\n)\n\n//go:embed a.txt b/*\nvar s string\n",
	"// +build linux,!cgo\n\npackage a\nimport \"C\"\n",
	"/* c */ package a; import \"b\"; import (\"c\"; \"d\")\nvar x = 1\n",
	"package a\nimport \"b\" \nimport(\n\"c\"\n)\n/* x */ func f() {}\n",
	"\xef\xbb\xbfpackage a\nimport \"b\"\n",
	"//go:build ignore\n\npackage main\n",
	"//go:build (linux || darwin) && !windows\n// +build linux darwin\n\npackage a\n",
	"package documentation\n",
	"package a_test\nimport \"testing\"\n",
	"package a\nimport `b/c`\nimport \"d\\x2f\"\n",
	"package a\nif x\n",
	"package a\nimport \"embed\"\n//go:embed \"a b\" `c`\n//go:embed d\n//go:embedx\nvar s string\n",
	"package a;;import \"b\"\n",
	"package 1\n",
	"package a\nimport (\n\"a\"\n\"b\"",
	"//go:build linux\n//go:build darwin\npackage a\n",
	"package a\nimportx \"y\"\n",
	"package a /* \n */ import \"b\" /* \n */\nfunc f(){}",
	"package a\x00\n",
	"package a\n// \xff\nimport \"b\"\n",
	"package a\nimport \"b\"\r\n//go:embed x\r\n",
	"\xef\xbb\xbf\xef\xbb\xbfpackage a\n",
}

var headerNames = []string{"a.go", "a_test.go", "a_linux.go", "a_windows.go", "a_linux_amd64_test.go", "a_ios.go", "a_arm64.go"}

func FuzzHeader(f *testing.F) {
	for i, s := range headerSeeds {
		f.Add(uint8(i), []byte(s))
	}
	f.Fuzz(func(t *testing.T, sel uint8, src []byte) {
		name := headerNames[int(sel)%len(headerNames)]
		for cname, mk := range testContexts {
			var st stats
			if err := compareOne(mk(), name, src, &st); err != nil {
				t.Fatalf("%s %s: %v\n%q", cname, name, err, src)
			}
		}
	})
}

func TestHeaderSeedsDecideEverythingPlain(t *testing.T) {
	var st stats
	for i, s := range headerSeeds[:6] {
		if err := compareOne(testContexts["linux"](), headerNames[i%2], []byte(s), &st); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	if st.declined.Load() > 2 {
		t.Errorf("%d of %d plain seeds declined", st.declined.Load(), st.files.Load())
	}
}
