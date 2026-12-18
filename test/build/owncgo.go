package build

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/test/envx"
	"github.com/versatile-sh/vxc/test/sched"
)

const runtimeCgo = "runtime/cgo"

var cgoWeCompile = []string{"net", "os/user", "plugin", runtimeCgo}

type cgoWork struct {
	unit             cgoUnit
	env              map[string]string
	goFiles, objects []string
	err              error
}

func (w *cgoWork) planned() []string {
	return append(w.unit.goFiles(), w.unit.obj+"_cgo_import.go")
}

func (s *schedBatch) planCgoWork(ctx context.Context) {
	if s.holds == nil || !s.holds.empty || s.env["GOOS"] != "linux" || s.env["GOARCH"] != "amd64" {
		return
	}
	if _, err := envx.LookPath(s.c.env, true, s.env["CC"]); err != nil {
		return
	}
	roots := map[string]*cgoWork{}
	var env map[string]string
	for id, n := range s.nodes {
		if !n.root {
			continue
		}
		if !n.pkg.Standard || !slices.Contains(cgoWeCompile, id) || s.withSyso(n.pkg) {
			return
		}
		if env == nil {
			var err error
			if env, err = goEnv(ctx, s.dir, s.c.asked, slices.Concat(cgoEnvKeys, cgoSettings)...); err != nil {
				return
			}
			maps.Copy(env, s.env)
		}
		p := Package{ImportPath: id, Dir: n.pkg.Dir, CgoFiles: n.pkg.CgoFiles}
		scan, err := scanDir(p, env, s.c.tags)
		if err != nil || !slices.Equal(scan.GoFiles, n.pkg.GoFiles) || !slices.Equal(scan.SFiles, n.pkg.SFiles) {
			return
		}
		unit, err := planCgo(p, scan, env, filepath.Join(s.work, archiveName(id)+".obj"), true)
		if err != nil {
			return
		}
		roots[id] = &cgoWork{unit: unit, env: env}
	}
	s.ownCgo = len(roots) > 0
	for id, w := range roots {
		s.nodes[id].cgo = w
	}
}

func (s *schedBatch) withSyso(n *Node) bool {
	return slices.ContainsFunc(append(slices.Clone(n.Deps), n.ImportPath), func(id string) bool {
		d := s.graph.nodes[id]
		return d != nil && len(d.SysoFiles) > 0
	})
}

func (s *schedBatch) listedByGo(n *schedNode) bool { return n.exported && !s.ownCgo }

func (s *schedBatch) cgoTask(n *schedNode) sched.Task {
	w := n.cgo
	return sched.Task{ID: "cgo " + n.pkg.ImportPath, Cost: sourceBytes(n.pkg), Weight: 1, Run: func(ctx context.Context) error {
		if w.goFiles, w.objects, w.err = s.c.runCgo(ctx, w.unit, w.env); w.err == nil && !slices.Equal(w.goFiles, w.planned()) {
			w.err = unsupported("the C libraries of %s do not link", n.pkg.ImportPath)
		}
		return nil
	}}
}

func (s *schedBatch) cgoFromGo(ctx context.Context, n *schedNode) (string, error) {
	exports, err := s.exported(ctx)
	if err != nil {
		return "", err
	}
	theirs := exports[n.pkg.ImportPath]
	if theirs.Export == "" {
		return "", unsupported("go list reported no export data for %s", n.pkg.ImportPath)
	}
	for _, imp := range s.compiledImports(n.pkg) {
		if !s.sameExport(s.nodes[imp].out, exports[imp].Export) {
			return "", unsupported("go compiled %s against another %s", n.pkg.ImportPath, imp)
		}
	}
	made := slices.DeleteFunc(slices.Clone(theirs.CompiledGoFiles), func(f string) bool { return !filepath.IsAbs(f) })
	planned := n.cgo.planned()
	if len(made) > len(planned) || os.MkdirAll(n.cgo.unit.obj, 0o750) != nil {
		return "", unsupported("go generated other files for %s", n.pkg.ImportPath)
	}
	for i, dst := range planned {
		if i < len(made) {
			err = copyFile(made[i], dst)
		} else {
			err = writeFile(dst, []byte("package "+n.pkg.Name+"\n"))
		}
		if err != nil {
			return "", err
		}
	}
	return theirs.Export, nil
}

func (s *schedBatch) sameExport(ours, theirs string) bool {
	if ours == "" || theirs == "" {
		return false
	}
	if ours == theirs {
		return true
	}
	sum, err := s.c.objs.exportSum(ours, s.c.work)
	if err != nil {
		return false
	}
	want, err := sharedExportSum(theirs)
	return err == nil && sum == want
}

func (s *schedBatch) compiledImports(n *Node) []string {
	return slices.DeleteFunc(slices.Concat(n.Imports, cgoImplied(s.graph, n)), func(imp string) bool { return imp == "unsafe" || imp == "C" })
}

func (s *schedBatch) rememberedFiles(n *schedNode, work, dir string, at int) ([]string, error) {
	if !s.ownCgo {
		return s.exports[n.pkg.ImportPath].CompiledGoFiles, nil
	}
	if n.cgo == nil {
		return n.pkg.CompiledGoFiles, nil
	}
	out := slices.Clone(n.pkg.GoFiles)
	for i, f := range n.cgo.planned() {
		name := strconv.Itoa(at) + "-" + strconv.Itoa(i) + ".go"
		if err := copyFile(f, filepath.Join(work, name)); err != nil {
			return nil, err
		}
		out = append(out, filepath.Join(dir, name))
	}
	return out, nil
}

func archiveName(path string) string { return strings.NewReplacer("/", "_", ".", "_").Replace(path) }
