package resultcache

import (
	"bytes"
	"go/parser"
	"go/token"
	"io"
	"os"
	pathpkg "path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/kit/load"
)

func placeNames(pkg string) []string {
	switch pkg {
	case "runtime":
		return []string{"Caller", "Callers", "CallersFrames", "FuncForPC", "Stack"}
	case "runtime/debug":
		return []string{"Stack", "PrintStack"}
	case "log":
		return []string{"Llongfile"}
	case "log/slog":
		return []string{"HandlerOptions"}
	}
	return nil
}

var placeImports = []string{"runtime", "runtime/debug", "log", "log/slog"}

var placeAlways = []string{"runtime/pprof", "net/http/pprof", "debug/gosym"}

// TellsPlace returns the tested import paths whose test binary links code outside the standard library that can ask where
// it was compiled: its result may depend on the directory of the checkout, and no test log shows that.
func TellsPlace(pkgs []*load.Package) map[string]bool {
	memo := map[*load.Package]bool{}
	var tells func(q *load.Package) bool
	tells = func(q *load.Package) bool {
		if q.Standard {
			return false
		}
		if v, ok := memo[q]; ok {
			return v
		}
		memo[q] = true
		hit := asksPlace(q)
		for _, i := range q.Imported {
			hit = tells(i) || hit
		}
		memo[q] = hit
		return hit
	}
	out := map[string]bool{}
	for _, p := range pkgs {
		if tested, isMain := strings.CutSuffix(p.ImportPath, ".test"); isMain && slices.ContainsFunc(p.Imported, tells) {
			out[tested] = true
		}
	}
	return out
}

func asksPlace(p *load.Package) bool {
	if slices.ContainsFunc(p.Imports, func(i string) bool { return slices.Contains(placeAlways, i) }) {
		return true
	}
	if !slices.ContainsFunc(p.Imports, func(i string) bool { return placeNames(i) != nil }) {
		return false
	}
	return slices.ContainsFunc(slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles), func(f string) bool {
		return fileAsksPlace(filepath.Join(p.Dir, f))
	})
}

func readIn(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func fileAsksPlace(path string) bool {
	data, err := readIn(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return true
	}
	if !slices.ContainsFunc(placeWords(), func(w []byte) bool { return bytes.Contains(data, w) }) {
		return false
	}
	f, err := parser.ParseFile(token.NewFileSet(), path, data, parser.ImportsOnly)
	if err != nil {
		return true
	}
	for _, spec := range f.Imports {
		name, _ := strconv.Unquote(spec.Path.Value)
		words := placeNames(name)
		if words == nil {
			continue
		}
		local := pathpkg.Base(name)
		if spec.Name != nil {
			local = spec.Name.Name
		}
		if local == "." || slices.ContainsFunc(words, func(w string) bool { return containsName(data, local+"."+w) }) {
			return true
		}
	}
	return false
}

var (
	placeOnce  sync.Once
	placeBytes [][]byte
)

func placeWords() [][]byte {
	placeOnce.Do(func() {
		for _, imp := range placeImports {
			for _, n := range placeNames(imp) {
				placeBytes = append(placeBytes, []byte(n))
			}
		}
	})
	return placeBytes
}

func containsName(data []byte, name string) bool {
	letter := func(c byte) bool {
		return c == '_' || c >= utf8.RuneSelf || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z'
	}
	for at := 0; ; {
		i := bytes.Index(data[at:], []byte(name))
		if i < 0 {
			return false
		}
		from, to := at+i, at+i+len(name)
		if (from == 0 || !letter(data[from-1])) && (to == len(data) || !letter(data[to])) {
			return true
		}
		at = to
	}
}
