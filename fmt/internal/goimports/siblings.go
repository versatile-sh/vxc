package goimports

import (
	"context"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/parser/syntax"
)

type sibling struct {
	name    string
	pkg     string
	globals map[string]bool
	imports []ImportInfo
	refs    References
}

func (s *sibling) addGlobals(globals map[string]bool) {
	for g := range s.globals {
		globals[g] = true
	}
}

func (s *sibling) importInfos() []*ImportInfo {
	out := make([]*ImportInfo, len(s.imports))
	for i, imp := range s.imports {
		out[i] = &imp
	}
	return out
}

func (s *sibling) references() References {
	refs := make(References, len(s.refs))
	for k, v := range s.refs {
		refs[k] = maps.Clone(v)
	}
	return refs
}

// SiblingCache keeps the summaries of the Go files of the directories read last, so a run parses each directory once
// instead of once per file that needs its siblings; the zero value is ready.
type SiblingCache struct {
	mu    sync.Mutex
	dirs  map[string]*siblingDir
	order []string
}

type siblingDir struct {
	once  sync.Once
	files []*sibling
}

const siblingDirs = 16

// Forget drops what is known of dir, after one of its files was rewritten.
func (c *SiblingCache) Forget(dir string) {
	c.mu.Lock()
	delete(c.dirs, dir)
	c.mu.Unlock()
}

func (c *SiblingCache) dir(dir string) []*sibling {
	c.mu.Lock()
	d, ok := c.dirs[dir]
	if !ok {
		if c.dirs == nil {
			c.dirs = map[string]*siblingDir{}
		}
		d = &siblingDir{}
		c.dirs[dir] = d
		c.order = append(c.order, dir)
		if len(c.order) > siblingDirs {
			delete(c.dirs, c.order[0])
			c.order = c.order[1:]
		}
	}
	c.mu.Unlock()
	d.once.Do(func() { d.files = summarize(dir) })
	return d.files
}

type siblingSource interface {
	Siblings() *SiblingCache
}

func siblingsOf(ctx context.Context, source Source, srcDir, filename string) ([]*sibling, error) {
	var all []*sibling
	if s, ok := source.(siblingSource); ok {
		all = s.Siblings().dir(srcDir)
	} else {
		all = summarize(srcDir)
	}
	considerTests := strings.HasSuffix(filename, "_test.go")
	base := filepath.Base(filename)
	var out []*sibling
	for _, s := range all {
		if s.name == base || !considerTests && strings.HasSuffix(s.name, "_test.go") {
			continue
		}
		out = append(out, s)
	}
	return out, ctx.Err()
}

func summarize(dir string) []*sibling {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	p := syntax.Parser{Bodies: syntax.All}
	var out []*sibling
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		src, err := os.ReadFile(filepath.Clean(filepath.Join(dir, e.Name())))
		if err != nil {
			continue
		}
		if s := storeSibling(&p, e.Name(), src); s != nil {
			out = append(out, s)
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, e.Name()), src, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		s := &sibling{name: e.Name(), pkg: f.Name.Name, globals: map[string]bool{}, refs: collectReferences(f)}
		addGlobals(f, s.globals)
		for _, imp := range collectImports(f) {
			s.imports = append(s.imports, *imp)
		}
		out = append(out, s)
	}
	return out
}
