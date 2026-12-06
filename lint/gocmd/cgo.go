package gocmd

import (
	"bytes"
	"go/build/constraint"
	"slices"
	"strings"
	"unicode"
)

const (
	refPath    = 'd'
	refUnknown = "?"
)

func cgoLines(src []byte) []string {
	if !bytes.Contains(src, []byte("#cgo")) {
		return nil
	}
	var out, builds []string
	header, found := true, false
	for line := range bytes.Lines(src) {
		text := strings.TrimSpace(string(line))
		if header {
			switch {
			case constraint.IsGoBuild(text):
				builds = append(builds, text)
			case strings.HasPrefix(text, "package ") || strings.Contains(text, "/*"):
				header = false
			}
		}
		text = strings.TrimSpace(strings.TrimLeft(text, "/*"))
		if rest, ok := strings.CutPrefix(text, "#cgo"); ok && rest != "" && (rest[0] == ' ' || rest[0] == '\t') {
			out = append(out, text)
			found = true
		}
	}
	if !found {
		return nil
	}
	if len(builds) == 1 {
		out = append(out, builds[0])
	}
	return out
}

type buildContext struct {
	goos, goarch string
	tags         []string
}

func contextOf(env Env, args []string) buildContext {
	b := buildContext{goos: env.GOOS, goarch: env.GOARCH}
	for _, a := range slices.Concat(strings.Fields(env.GoFlags), args) {
		if v, ok := strings.CutPrefix("-"+strings.TrimLeft(a, "-"), "-tags="); ok && strings.HasPrefix(a, "-") {
			b.tags = strings.FieldsFunc(v, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
		}
	}
	return b
}

var (
	knownOS = []string{"aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js", "linux", "nacl", "netbsd",
		"openbsd", "plan9", "solaris", "wasip1", "windows", "zos"}
	knownArch = []string{"386", "amd64", "amd64p32", "arm", "armbe", "arm64", "arm64be", "loong64", "mips", "mipsle", "mips64",
		"mips64le", "mips64p32", "mips64p32le", "ppc", "ppc64", "ppc64le", "riscv", "riscv64", "s390", "s390x", "sparc", "sparc64", "wasm"}
	toolchainTags = []string{"cgo", "gc", "gccgo", "unix", "boringcrypto", "race", "msan", "asan"}
	impliedOS     = map[string]string{"android": "linux", "ios": "darwin", "illumos": "solaris"}
)

func (b buildContext) tag(name string) int {
	switch {
	case name == b.goos || name == b.goarch || name == impliedOS[b.goos] || slices.Contains(b.tags, name):
		return 1
	case slices.Contains(knownOS, name) || slices.Contains(knownArch, name):
		return -1
	case slices.Contains(toolchainTags, name) || strings.Contains(name, "."):
		return 0
	}
	return -1
}

func (b buildContext) eval(x constraint.Expr) int {
	switch x := x.(type) {
	case *constraint.TagExpr:
		return b.tag(x.Tag)
	case *constraint.NotExpr:
		return -b.eval(x.X)
	case *constraint.AndExpr:
		return min(b.eval(x.X), b.eval(x.Y))
	case *constraint.OrExpr:
		return max(b.eval(x.X), b.eval(x.Y))
	}
	return 0
}

func (b buildContext) nameExcluded(name string) bool {
	name, _, _ = strings.Cut(name, ".")
	l := strings.Split(name, "_")
	if len(l) < 2 {
		return false
	}
	l = l[1:]
	if l[len(l)-1] == "test" {
		l = l[:len(l)-1]
	}
	n := len(l)
	switch {
	case n >= 2 && slices.Contains(knownOS, l[n-2]) && slices.Contains(knownArch, l[n-1]):
		return b.tag(l[n-2]) < 0 || b.tag(l[n-1]) < 0
	case n >= 1 && (slices.Contains(knownOS, l[n-1]) || slices.Contains(knownArch, l[n-1])):
		return b.tag(l[n-1]) < 0
	}
	return false
}

func (b buildContext) condition(fields []string) int {
	if len(fields) == 0 {
		return 1
	}
	anyOf := -1
	for _, f := range fields {
		allOf := 1
		for term := range strings.SplitSeq(f, ",") {
			name, negated := strings.CutPrefix(term, "!")
			v := b.tag(name)
			if negated {
				v = -v
			}
			allOf = min(allOf, v)
		}
		anyOf = max(anyOf, allOf)
	}
	return anyOf
}

func (b buildContext) refs(file string, lines []string) []string {
	if len(lines) == 0 || b.nameExcluded(file) {
		return nil
	}
	var refs []string
	for _, line := range lines {
		if constraint.IsGoBuild(line) {
			if x, err := constraint.Parse(line); err == nil && b.eval(x) < 0 {
				return nil
			}
			continue
		}
		verbs, args, ok := strings.Cut(strings.TrimPrefix(line, "#cgo"), ":")
		fields := strings.Fields(verbs)
		switch {
		case !ok || len(fields) == 0:
			refs = append(refs, refUnknown)
		case b.condition(fields[:len(fields)-1]) < 0:
		case fields[len(fields)-1] == "pkg-config":
			refs = append(refs, refUnknown)
		default:
			refs = append(refs, flagRefs(args)...)
		}
	}
	return refs
}

var (
	joinedPathFlags = []string{"-isystem", "-iquote", "-idirafter", "-include", "-imacros", "-isysroot", "--sysroot", "-iprefix", "-iwithprefixbefore", "-iwithprefix", "-iframework", "-I", "-L", "-F", "-B"}
	valueFlags      = []string{"-framework", "-weak_framework", "-arch", "-x", "-D", "-U", "-u", "-l", "-o", "-MF", "-MT", "-MQ", "-Xlinker", "-Xpreprocessor", "-Xassembler", "-Xclang", "-target", "-T", "-e", "-z"}
	macroFlags      = []string{"-D", "-U"}
)

func flagRefs(args string) []string {
	fields, ok := splitQuoted(args)
	if !ok || strings.Contains(strings.ReplaceAll(args, "${SRCDIR}", ""), "$") {
		return []string{refUnknown}
	}
	var refs []string
	for i := 0; i < len(fields); i++ {
		a := fields[i]
		switch {
		case !strings.HasPrefix(a, "-"):
			refs = append(refs, string(refPath)+a)
			continue
		case slices.Contains(valueFlags, a):
			i++
			continue
		case slices.ContainsFunc(macroFlags, func(f string) bool { return strings.HasPrefix(a, f) }):
			continue
		}
		flag := ""
		for _, f := range joinedPathFlags {
			if strings.HasPrefix(a, f) {
				flag = f
				break
			}
		}
		switch path := strings.TrimPrefix(strings.TrimPrefix(a, flag), "="); {
		case flag == "":
			if strings.ContainsAny(a, "/@") || strings.Contains(a, "${SRCDIR}") {
				refs = append(refs, refUnknown)
			}
		case path != "":
			refs = append(refs, string(refPath)+path)
		case i+1 < len(fields):
			i++
			refs = append(refs, string(refPath)+fields[i])
		default:
			refs = append(refs, refUnknown)
		}
	}
	return refs
}

func splitQuoted(s string) ([]string, bool) {
	var args []string
	var arg []rune
	var quote rune
	escaped, open := false, false
	for _, r := range s {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
			continue
		case quote != 0:
			if r == quote {
				quote = 0
				continue
			}
		case r == '"' || r == '\'':
			quote, open = r, true
			continue
		case unicode.IsSpace(r):
			if open || len(arg) > 0 {
				args = append(args, string(arg))
				arg, open = nil, false
			}
			continue
		}
		arg = append(arg, r)
	}
	if open || len(arg) > 0 {
		args = append(args, string(arg))
	}
	return args, quote == 0 && !escaped
}
