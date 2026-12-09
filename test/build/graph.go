package build

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
)

// Node is one package of a Graph as go list reports it, including the test variants that go list -test adds.
type Node struct {
	ImportPath   string
	Name         string
	Dir          string
	Standard     bool
	DepOnly      bool
	ForTest      string
	Imports      []string
	ImportMap    map[string]string
	GoFiles      []string
	CgoFiles     []string
	CFiles       []string
	CXXFiles     []string
	SFiles       []string
	HFiles       []string
	SysoFiles    []string
	TestGoFiles  []string
	XTestGoFiles []string
	EmbedFiles   []string
	GODEBUG      string `json:"DefaultGODEBUG"`
	Module       *struct{ GoVersion string }
	Error        *struct{ Err string }
}

// Graph is the package graph of a go list -deps -test run, with no build behind it.
type Graph struct {
	nodes map[string]*Node
	order []string
}

// LoadGraph runs go list -deps -test over patterns from dir and returns the graph without compiling anything.
func LoadGraph(ctx context.Context, dir string, env, flags, patterns []string) (*Graph, error) {
	args := slices.Concat([]string{"list", "-e", "-json=ImportPath,Name,Dir,Standard,DepOnly,ForTest,Imports,ImportMap,GoFiles,CgoFiles,CFiles,CXXFiles,SFiles,HFiles,SysoFiles,TestGoFiles,XTestGoFiles,EmbedFiles,DefaultGODEBUG,Module,Error", "-test", "-deps"}, flags, patterns)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir, cmd.Env = dir, env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: go list: %v: %s", ErrUnsupported, err, bytes.TrimSpace(stderr.Bytes()))
	}
	g := &Graph{nodes: map[string]*Node{}}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var n Node
		if err := dec.Decode(&n); errors.Is(err, io.EOF) {
			return g, nil
		} else if err != nil {
			return nil, err
		}
		if _, dup := g.nodes[n.ImportPath]; !dup {
			g.order = append(g.order, n.ImportPath)
		}
		g.nodes[n.ImportPath] = &n
	}
}

// Node returns the package with the given go list import path, variant suffix included.
func (g *Graph) Node(id string) (*Node, bool) {
	n, ok := g.nodes[id]
	return n, ok
}

// Order lists every package after all of its imports.
func (g *Graph) Order() []string { return slices.Clone(g.order) }

// Deps returns the sorted transitive imports of id, as go list reports them in its Deps field.
func (g *Graph) Deps(id string) []string {
	seen := map[string]bool{}
	var walk func(string)
	walk = func(p string) {
		n, ok := g.nodes[p]
		if !ok {
			return
		}
		for _, imp := range n.Imports {
			if to, ok := n.ImportMap[imp]; ok {
				imp = to
			}
			if imp != "C" && !seen[imp] {
				seen[imp] = true
				walk(imp)
			}
		}
	}
	walk(id)
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}
