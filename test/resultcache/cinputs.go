package resultcache

import (
	"bytes"
	gobuild "go/build"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
)

type cScan struct {
	dir, module   string
	quoted, angle []string
	names         []string
	exact         bool
}

var scannedC = map[string]bool{
	".c": true, ".h": true, ".cc": true, ".cpp": true, ".cxx": true, ".hh": true, ".hpp": true, ".hxx": true, ".s": true, ".S": true, ".sx": true,
}

var unscannedC = map[string]bool{".m": true, ".f": true, ".F": true, ".for": true, ".f90": true, ".swig": true, ".swigcxx": true}

func goCountsAll(p *load.Package, names []string) bool {
	if !p.Cgo || p.Standard {
		return true
	}
	if p.Module == nil || p.Module.Dir == "" {
		return false
	}
	s := &cScan{dir: p.Dir, module: p.Module.Dir, names: names, exact: true}
	sources := make([][]byte, len(p.CgoFiles))
	for i, name := range p.CgoFiles {
		src, err := os.ReadFile(filepath.Clean(filepath.Join(p.Dir, name)))
		if err != nil {
			return false
		}
		sources[i] = src
		s.directives(src)
	}
	for _, src := range sources {
		s.scan(src, true)
	}
	for _, name := range names {
		switch ext := filepath.Ext(name); {
		case unscannedC[ext]:
			return false
		case scannedC[ext]:
			src, err := os.ReadFile(filepath.Clean(filepath.Join(p.Dir, name)))
			if err != nil {
				return false
			}
			s.scan(src, false)
		}
	}
	return s.exact
}

func (s *cScan) directives(src []byte) {
	for line := range bytes.Lines(src) {
		_, after, found := strings.Cut(string(line), "#cgo")
		if !found {
			continue
		}
		head, flags, ok := strings.Cut(after, ":")
		if !ok {
			continue
		}
		words := strings.Fields(head)
		if len(words) == 0 {
			s.exact = false
			continue
		}
		flags = strings.ReplaceAll(flags, "${SRCDIR}", s.dir)
		if strings.ContainsAny(flags, "\"'\\$") || strings.ContainsAny(s.dir, " \t") {
			s.exact = false
			continue
		}
		switch words[len(words)-1] {
		case "CFLAGS", "CPPFLAGS", "CXXFLAGS":
			s.compileFlags(strings.Fields(flags))
		case "LDFLAGS":
			s.exact = s.exact && !slices.ContainsFunc(strings.Fields(flags), linksAFile)
		default:
			s.exact = false
		}
	}
}

var folderFlags = []string{"-iquote", "-isystem", "-idirafter", "-I"}

var pathFlags = append([]string{"-include", "-imacros", "-B", "-L", "-T"}, folderFlags...)

var plainFlags = []string{"-O", "-W", "-f", "-g", "-m", "-std=", "-pthread", "-ansi", "-pedantic", "-w", "-pipe", "-c"}

func (s *cScan) compileFlags(flags []string) {
	for i := 0; i < len(flags); i++ {
		f := flags[i]
		k := slices.IndexFunc(folderFlags, func(name string) bool { return strings.HasPrefix(f, name) })
		if k < 0 {
			s.exact = s.exact && !namesAFile(f)
			continue
		}
		dir := strings.TrimPrefix(f, folderFlags[k])
		if dir == "" {
			if i++; i == len(flags) {
				s.exact = false
				return
			}
			dir = flags[i]
		}
		if leavesAFolder(strings.TrimPrefix(dir, s.dir)) {
			s.exact = false
			return
		}
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(s.dir, dir)
			s.exact = s.exact && below(s.module, dir)
		}
		if !below(s.module, dir) {
			continue
		}
		s.quoted = append(s.quoted, dir)
		if folderFlags[k] != "-iquote" {
			s.angle = append(s.angle, dir)
		}
	}
}

func namesAFile(flag string) bool {
	if strings.HasPrefix(flag, "-D") || strings.HasPrefix(flag, "-U") {
		return false
	}
	_, value, _ := strings.Cut(flag, "=")
	for _, word := range []string{"profile", "plugin", "probabilities"} {
		if strings.Contains(flag, word) {
			return true
		}
	}
	return !slices.ContainsFunc(plainFlags, func(name string) bool { return strings.HasPrefix(flag, name) }) || strings.ContainsAny(value, "/.@") || strings.Contains(flag, ",")
}

func linksAFile(flag string) bool {
	if lib, ok := strings.CutPrefix(flag, "-l"); ok {
		return !libcLibraries[lib]
	}
	if rest, ok := strings.CutPrefix(flag, "-Wl,"); ok {
		return slices.ContainsFunc(strings.Split(rest, ","), func(part string) bool {
			lib, ok := strings.CutPrefix(part, "-l")
			return ok && !libcLibraries[lib] || !strings.HasPrefix(part, "-") || strings.Contains(part, "=") || strings.HasPrefix(part, "-T")
		})
	}
	return !slices.Contains([]string{"-pthread", "-static", "-s", "-g", "-rdynamic"}, flag) && !strings.HasPrefix(flag, "-O") && !strings.HasPrefix(flag, "-m")
}

func leavesAFolder(path string) bool {
	entered := false
	for part := range strings.SplitSeq(filepath.ToSlash(path), "/") {
		if part == ".." && entered {
			return true
		}
		entered = entered || part != "" && part != "." && part != ".."
	}
	return false
}

func below(root, path string) bool {
	return path == root || strings.HasPrefix(path, root+string(filepath.Separator))
}

func (s *cScan) counted(path string) bool {
	dir, name := filepath.Split(path)
	if filepath.Clean(dir) != s.dir || !slices.Contains(s.names, name) {
		return false
	}
	src, err := os.ReadFile(filepath.Clean(path))
	if err != nil || bytes.Contains(src, []byte("go:build")) || bytes.Contains(src, []byte("+build")) {
		return false
	}
	nowhere := gobuild.Context{GOOS: "none", GOARCH: "none", Compiler: "gc"}
	ok, err := nowhere.MatchFile(s.dir, name)
	return ok && err == nil
}

func (s *cScan) scan(src []byte, goFile bool) {
	if lower := bytes.ToLower(src); bytes.Contains(lower, []byte(".incbin")) || bytes.Contains(lower, []byte(".include")) {
		s.exact = false
	}
	for line := range bytes.Lines(src) {
		if bytes.Contains(line, []byte("__has_include")) || bytes.Contains(line, []byte("__has_embed")) {
			s.exact = false
		}
		if bytes.IndexByte(line, '#') < 0 && !bytes.Contains(line, []byte("%:")) && !bytes.Contains(line, []byte("??=")) {
			continue
		}
		text := string(line)
		s.directive(text, goFile)
		for {
			_, rest, ok := strings.Cut(text, "*/")
			if !ok {
				break
			}
			text = rest
			s.directive(text, goFile)
		}
	}
}

var otherDirectives = []string{"define", "undef", "if", "ifdef", "ifndef", "elif", "elifdef", "elifndef", "else", "endif", "error", "warning", "pragma", "line", "ident", "cgo"}

func (s *cScan) directive(line string, goFile bool) {
	line = strings.TrimSpace(line)
	if goFile {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "//"), "/*"))
	}
	if strings.HasPrefix(line, "%:") || strings.HasPrefix(line, "??=") {
		s.exact = false
		return
	}
	rest, ok := strings.CutPrefix(line, "#")
	if !ok {
		return
	}
	rest = strings.TrimSpace(rest)
	word := rest
	if i := strings.IndexFunc(rest, func(r rune) bool { return r < 'a' || r > 'z' }); i >= 0 && !strings.HasPrefix(rest[i:], "_") {
		word = rest[:i]
	} else if strings.HasPrefix(rest, "include_next") {
		word = "include_next"
	}
	switch arg := strings.TrimSpace(strings.TrimPrefix(rest, word)); word {
	case "include", "include_next", "import":
		s.include(arg)
	case "embed":
		s.exact = false
	default:
		known := word == "" && !strings.HasPrefix(rest, "/") || slices.Contains(otherDirectives, word)
		s.exact = s.exact && (known || !strings.HasSuffix(rest, "\\") && !strings.Contains(rest, "/*")) && rest != "\\"
	}
}

func (s *cScan) include(arg string) {
	var name string
	var ok bool
	dirs := s.angle
	switch {
	case strings.HasPrefix(arg, `"`):
		name, _, ok = strings.Cut(arg[1:], `"`)
		dirs = append([]string{s.dir}, s.quoted...)
	case strings.HasPrefix(arg, "<"):
		name, _, ok = strings.Cut(arg[1:], ">")
	}
	if !ok || name == "" || leavesAFolder(name) {
		s.exact = false
		return
	}
	if filepath.IsAbs(name) {
		dirs = []string{""}
	}
	for _, dir := range dirs {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			continue
		}
		s.exact = s.exact && (s.counted(path) || filepath.IsAbs(name) && !below(s.module, path))
		return
	}
	s.exact = s.exact && strings.HasPrefix(arg, "<")
}
