package load

import (
	"bytes"
	"go/build"
	"go/build/constraint"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
)

var knownOS = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "hurd": true, "illumos": true, "ios": true,
	"js": true, "linux": true, "nacl": true, "netbsd": true, "openbsd": true, "plan9": true, "solaris": true, "wasip1": true,
	"windows": true, "zos": true,
}

var unixOS = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "hurd": true, "illumos": true, "ios": true,
	"linux": true, "netbsd": true, "openbsd": true, "solaris": true,
}

var knownArch = map[string]bool{
	"386": true, "amd64": true, "amd64p32": true, "arm": true, "armbe": true, "arm64": true, "arm64be": true, "loong64": true,
	"mips": true, "mipsle": true, "mips64": true, "mips64le": true, "mips64p32": true, "mips64p32le": true, "ppc": true,
	"ppc64": true, "ppc64le": true, "riscv": true, "riscv64": true, "s390": true, "s390x": true, "sparc": true, "sparc64": true,
	"wasm": true,
}

const (
	exprFalse int8 = iota
	exprTrue
	exprBad
	exprSkip
	maxExprs = 2048
)

var (
	slashSlash = []byte("//")
	slashStar  = []byte("/*")
	starSlash  = []byte("*/")
	plusBuild  = []byte("+build")
	goBuildTag = []byte("//go:build")
)

type matcher struct {
	goos, goarch, compiler string
	cgo                    bool
	tags                   map[string]struct{}
	eval                   func(string) bool
	open                   func(string) (io.ReadCloser, error)
	pool                   sync.Pool
}

func newMatcher(ctx build.Context) *matcher {
	if ctx.UseAllFiles || ctx.ReadDir != nil || ctx.OpenFile != nil || ctx.JoinPath != nil || ctx.IsDir != nil {
		return nil
	}
	m := &matcher{goos: ctx.GOOS, goarch: ctx.GOARCH, compiler: ctx.Compiler, cgo: ctx.CgoEnabled, open: openOS}
	m.tags = make(map[string]struct{}, len(ctx.BuildTags)+len(ctx.ToolTags)+len(ctx.ReleaseTags))
	for _, list := range [][]string{ctx.BuildTags, ctx.ToolTags, ctx.ReleaseTags} {
		for _, t := range list {
			m.tags[t] = struct{}{}
		}
	}
	m.eval = m.matchTag
	m.pool.New = func() any { return newScratch() }
	return m
}

func openOS(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (m *matcher) matchTag(name string) bool {
	if m.cgo && name == "cgo" {
		return true
	}
	if name == m.goos || name == m.goarch || name == m.compiler {
		return true
	}
	if m.goos == "android" && name == "linux" || m.goos == "illumos" && name == "solaris" || m.goos == "ios" && name == "darwin" {
		return true
	}
	if name == "unix" && unixOS[m.goos] {
		return true
	}
	if name == "boringcrypto" {
		name = "goexperiment.boringcrypto"
	}
	_, ok := m.tags[name]
	return ok
}

func (m *matcher) goodName(name string) bool {
	stem, _, _ := strings.Cut(name, ".")
	i := strings.IndexByte(stem, '_')
	if i < 0 {
		return true
	}
	rest := strings.TrimSuffix(stem[i:], "_test")
	j := strings.LastIndexByte(rest, '_')
	if j < 0 {
		return true
	}
	last := rest[j+1:]
	prev := rest[:j]
	second := prev[strings.LastIndexByte(prev, '_')+1:]
	if knownOS[second] && knownArch[last] {
		return m.matchTag(last) && m.matchTag(second)
	}
	if knownOS[last] || knownArch[last] {
		return m.matchTag(last)
	}
	return true
}

func (m *matcher) shouldBuild(s *scratch, content []byte) (match, ok bool) {
	end, goBuild, ok := constraintHeader(content)
	if !ok {
		return false, false
	}
	if goBuild != nil {
		switch m.exprValue(s, goBuild, true) {
		case exprTrue:
			return true, true
		case exprFalse:
			return false, true
		}
		return false, false
	}
	match = true
	for p := content[:end]; len(p) > 0; {
		line := p
		if i := bytes.IndexByte(line, '\n'); i >= 0 {
			line, p = line[:i], p[i+1:]
		} else {
			p = p[len(p):]
		}
		line = bytes.TrimSpace(line)
		if !bytes.HasPrefix(line, slashSlash) || !bytes.Contains(line, plusBuild) {
			continue
		}
		if m.exprValue(s, line, false) == exprFalse {
			match = false
		}
	}
	return match, true
}

func (m *matcher) exprValue(s *scratch, line []byte, goBuild bool) int8 {
	if v, ok := s.exprs[string(line)]; ok {
		return v
	}
	text := string(line)
	v := exprSkip
	if goBuild || constraint.IsPlusBuild(text) {
		v = exprBad
		if x, err := constraint.Parse(text); err == nil {
			v = exprFalse
			if x.Eval(m.eval) {
				v = exprTrue
			}
		} else if !goBuild {
			v = exprSkip
		}
	}
	if len(s.exprs) >= maxExprs {
		clear(s.exprs)
	}
	s.exprs[text] = v
	return v
}

func constraintHeader(content []byte) (end int, goBuild []byte, ok bool) {
	p := content
	ended := false
	inSlashStar := false
lines:
	for len(p) > 0 {
		line := p
		if i := bytes.IndexByte(line, '\n'); i >= 0 {
			line, p = line[:i], p[i+1:]
		} else {
			p = p[len(p):]
		}
		line = bytes.TrimSpace(line)
		if len(line) == 0 && !ended {
			end = len(content) - len(p)
			continue lines
		}
		if !bytes.HasPrefix(line, slashSlash) {
			ended = true
		}
		if !inSlashStar && isGoBuildLine(line) {
			if goBuild != nil {
				return 0, nil, false
			}
			goBuild = line
		}
		for len(line) > 0 {
			if inSlashStar {
				if i := bytes.Index(line, starSlash); i >= 0 {
					inSlashStar = false
					line = bytes.TrimSpace(line[i+len(starSlash):])
					continue
				}
				continue lines
			}
			if bytes.HasPrefix(line, slashSlash) {
				continue lines
			}
			if bytes.HasPrefix(line, slashStar) {
				inSlashStar = true
				line = bytes.TrimSpace(line[len(slashStar):])
				continue
			}
			break lines
		}
	}
	return end, goBuild, true
}

func isGoBuildLine(line []byte) bool {
	if !bytes.HasPrefix(line, goBuildTag) {
		return false
	}
	rest := line[len(goBuildTag):]
	return len(rest) == 0 || len(bytes.TrimSpace(rest)) < len(rest)
}

func fileExt(name string) string {
	i := strings.LastIndexByte(name, '.')
	if i < 0 {
		return ""
	}
	return name[i:]
}

var foreignExts = []string{".c", ".cc", ".cpp", ".cxx", ".m", ".f", ".F", ".for", ".f90", ".swig", ".swigcxx"}

func foreignExt(ext string) bool { return slices.Contains(foreignExts, ext) }

func asmExt(ext string) bool { return ext == ".s" || ext == ".S" || ext == ".sx" || ext == ".syso" }
