package parsebench

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime/metrics"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/golang/scan"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/tools/vxparser/compact"
	"github.com/versatile-sh/vxc/tools/vxparser/fork"
	"github.com/versatile-sh/vxc/tools/vxparser/syntax"
)

const goMode = parser.ParseComments | parser.SkipObjectResolution

type corpus struct {
	srcs   [][]byte
	bytes  int64
	tokens int64
}

var (
	loaded = map[string]*corpus{}
	mu     sync.Mutex
)

func load(b *testing.B, name string) *corpus {
	mu.Lock()
	defer mu.Unlock()
	if c, ok := loaded[name]; ok {
		return c
	}
	root := os.Getenv("VX_PARSE_CORPUS")
	if root == "" {
		b.Skip("set VX_PARSE_CORPUS to a directory holding prometheus, kubernetes and cobra")
	}
	files, err := golang.Files(filepath.Join(root, name))
	if err != nil {
		b.Fatal(err)
	}
	c := &corpus{}
	var sc scan.Scanner
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), f, src, goMode); err != nil {
			continue
		}
		if sc.Scan(src) != nil || len(sc.Errors()) > 0 {
			continue
		}
		c.srcs = append(c.srcs, src)
		c.bytes += int64(len(src))
		c.tokens += int64(sc.Len())
	}
	loaded[name] = c
	return c
}

type gcReading struct{ gc, busy float64 }

func readGC() gcReading {
	s := []metrics.Sample{{Name: "/cpu/classes/gc/total:cpu-seconds"}, {Name: "/cpu/classes/total:cpu-seconds"}, {Name: "/cpu/classes/idle:cpu-seconds"}}
	metrics.Read(s)
	return gcReading{s[0].Value.Float64(), s[1].Value.Float64() - s[2].Value.Float64()}
}

var engines = []struct {
	name string
	pass func(c *corpus) int
}{
	{"scan", func(c *corpus) int {
		var sc scan.Scanner
		n := 0
		for _, src := range c.srcs {
			if sc.Scan(src) == nil {
				n += sc.Len()
			}
		}
		return n
	}},
	{"goparser", func(c *corpus) int {
		fset := token.NewFileSet()
		n := 0
		for _, src := range c.srcs {
			if f, err := parser.ParseFile(fset, "a.go", src, goMode); err == nil {
				n += len(f.Decls)
			}
		}
		return n
	}},
	{"shallow", func(c *corpus) int {
		fset := token.NewFileSet()
		var p shallow.Parser
		none := func(*ast.File) port.Need { return port.Need{} }
		n := 0
		for _, src := range c.srcs {
			if f, _, err := p.Parse(fset, "a.go", src, none); err == nil {
				n += len(f.Decls)
			}
		}
		return n
	}},
	{"forkfull", func(c *corpus) int {
		fset := token.NewFileSet()
		var q fork.Parser
		n := 0
		for _, src := range c.srcs {
			if f, _, err := q.Parse(fset, "a.go", src, fork.ParseComments); err == nil {
				n += len(f.Decls)
			}
		}
		return n
	}},
	{"fork", func(c *corpus) int {
		fset := token.NewFileSet()
		var q fork.Parser
		n := 0
		for _, src := range c.srcs {
			if f, _, err := q.Parse(fset, "a.go", src, fork.ParseComments|fork.SkipBodies); err == nil {
				n += len(f.Decls)
			}
		}
		return n
	}},
	{"syntax", func(c *corpus) int {
		n := 0
		for _, src := range c.srcs {
			if f, err := syntax.Parse(syntax.NewFileBase("a.go"), bytes.NewReader(src), nil, nil, 0); err == nil {
				n += len(f.DeclList)
			}
		}
		return n
	}},
	{"outline", func(c *corpus) int {
		var sc scan.Scanner
		var t compact.Tree
		n := 0
		for _, src := range c.srcs {
			if sc.Scan(src) == nil && t.Build(&sc) {
				n += len(t.Nodes)
			}
		}
		return n
	}},
	{"outlineconvert", func(c *corpus) int {
		fset := token.NewFileSet()
		var q fork.Parser
		var t compact.Tree
		n := 0
		for _, src := range c.srcs {
			if !q.Prepare(fset, "a.go", src, fork.ParseComments|fork.SkipBodies) || !t.Build(q.Tokens()) {
				continue
			}
			for _, nd := range t.Nodes {
				if nd.Kind != compact.Spec {
					if _, err := q.Decl(int(nd.Prev)); err == nil {
						n++
					}
				}
			}
		}
		return n
	}},
}

func BenchmarkParse(b *testing.B) {
	for _, name := range []string{"cobra", "prometheus", "kubernetes"} {
		for _, e := range engines {
			b.Run("corpus="+name+"/engine="+e.name, func(b *testing.B) {
				c := load(b, name)
				b.SetBytes(c.bytes)
				b.ReportAllocs()
				before := readGC()
				for b.Loop() {
					if e.pass(c) == 0 {
						b.Fatal("nothing parsed")
					}
				}
				after := readGC()
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(c.tokens), "ns/token")
				if busy := after.busy - before.busy; busy > 0 {
					b.ReportMetric(100*(after.gc-before.gc)/busy, "gc-cpu-%")
				}
			})
		}
	}
}
