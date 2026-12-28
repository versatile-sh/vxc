package resultcache

import (
	"bytes"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/recovery"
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
func TellsPlace(pkgs []*load.Package) map[string]bool { return TellsPlaceIn(pkgs, nil) }

// TellsPlaceIn is TellsPlace with the memo of the run, so a file is read once however often a run asks.
func TellsPlaceIn(pkgs []*load.Package, files *FileHashes) map[string]bool {
	if files == nil {
		files = NewFileHashes(nil)
	}
	files.askPlaces(pkgs)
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
		hit := files.asksPlace(q)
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

func placeFiles(p *load.Package) (paths []string, always bool) {
	if slices.ContainsFunc(p.Imports, func(i string) bool { return slices.Contains(placeAlways, i) }) {
		return nil, true
	}
	if !slices.ContainsFunc(p.Imports, func(i string) bool { return placeNames(i) != nil }) {
		return nil, false
	}
	for _, f := range slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles) {
		paths = append(paths, filepath.Join(p.Dir, f))
	}
	return paths, false
}

func (f *FileHashes) asksPlace(p *load.Package) bool {
	paths, always := placeFiles(p)
	return always || slices.ContainsFunc(paths, func(path string) bool { return f.fileAsksPlace(path, nil) })
}

func (f *FileHashes) fileAsksPlace(path string, buf *bytes.Buffer) bool {
	if v, ok := f.places.Load(path); ok {
		return v.(bool)
	}
	if buf == nil {
		buf = new(bytes.Buffer)
	}
	asks := fileAsksPlace(path, buf)
	f.places.Store(path, asks)
	return asks
}

func (f *FileHashes) askPlaces(pkgs []*load.Package) {
	seen := map[*load.Package]bool{}
	queued := map[string]bool{}
	var todo [][]string
	var visit func(q *load.Package)
	visit = func(q *load.Package) {
		if seen[q] || q.Standard {
			return
		}
		seen[q] = true
		var fresh []string
		paths, _ := placeFiles(q)
		for _, path := range paths {
			if _, known := f.places.Load(path); !known && !queued[path] {
				queued[path] = true
				fresh = append(fresh, path)
			}
		}
		if len(fresh) > 0 {
			todo = append(todo, fresh)
		}
		for _, i := range q.Imported {
			visit(i)
		}
	}
	for _, p := range pkgs {
		if strings.HasSuffix(p.ImportPath, ".test") {
			for _, i := range p.Imported {
				visit(i)
			}
		}
	}
	if len(todo) == 0 {
		return
	}
	next := make(chan []string, len(todo))
	for _, paths := range todo {
		next <- paths
	}
	close(next)
	var wg recovery.Group
	for range min(hashWorkers, runtime.GOMAXPROCS(0), len(todo)) {
		wg.Spawn(func() {
			defer wg.Catch()
			var buf bytes.Buffer
			for paths := range next {
				for _, path := range paths {
					if f.fileAsksPlace(path, &buf) {
						break
					}
				}
			}
		})
	}
	wg.Wait()
}

func readInto(buf *bytes.Buffer, path string) ([]byte, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Stat(filepath.Base(path))
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fs.ErrInvalid
	}
	file, err := root.Open(filepath.Base(path))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	buf.Reset()
	buf.Grow(int(info.Size()) + bytes.MinRead)
	_, err = buf.ReadFrom(file)
	return buf.Bytes(), err
}

func fileAsksPlace(path string, buf *bytes.Buffer) bool {
	data, err := readInto(buf, path)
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
