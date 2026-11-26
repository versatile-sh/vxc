package typed

import (
	"go/ast"
	"go/token"
	"os"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/goast"
)

func (n *node) parseKept(fset *token.FileSet, files []string, srcs [][]byte) ([]*ast.File, bool) {
	s := scanners.Get().(*declScanner)
	defer scanners.Put(s)
	out := make([]*ast.File, 0, len(files))
	var bodies, skip []vx.NodeID
	for i, name := range files {
		src := srcs[i]
		if src == nil {
			b, err := os.ReadFile(name)
			if err != nil {
				return nil, false
			}
			src = b
		}
		f, err := s.lazy.Parse(src)
		if err != nil || f == nil || f.Aborted {
			return nil, false
		}
		s.use(f)
		skip = skip[:0]
		for _, d := range f.Root(1).Decls() {
			if f.Kind[d] != vx.KindFuncDecl {
				continue
			}
			fd := f.FuncDecl(d)
			if fd.Body() != 0 && !s.generic(fd) && !keep(n.g.want.set(), s.ident(fd.Name()), s.recv(fd)) {
				skip = append(skip, fd.Body())
			}
		}
		bodies = bodies[:0]
		for id, k := range f.Kind {
			if k != vx.KindBlockStmt || f.BlockStmt(vx.NodeID(id)).Lazy()&1 == 0 {
				continue
			}
			for len(skip) > 0 && skip[0] < vx.NodeID(id) {
				skip = skip[1:]
			}
			if len(skip) > 0 && skip[0] == vx.NodeID(id) {
				continue
			}
			bodies = append(bodies, vx.NodeID(id))
		}
		if s.lazy.ParseBodies(bodies) != nil {
			return nil, false
		}
		out = append(out, goast.Convert(fset, name, f))
	}
	return out, true
}
