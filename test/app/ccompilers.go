package app

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/recovery"
)

const unknownCompiler = "unknown"

var compilerPaths = []string{"CPATH", "C_INCLUDE_PATH", "CPLUS_INCLUDE_PATH", "OBJC_INCLUDE_PATH", "LIBRARY_PATH", "COMPILER_PATH", "GCC_EXEC_PREFIX"}

type compilers struct {
	once sync.Once
	told []string
}

func (c *compilers) versions(ctx context.Context, ld loaded) []string {
	if c == nil {
		return askCompilers(ctx, ld)
	}
	c.once.Do(func() { c.told = askCompilers(ctx, ld) })
	return c.told
}

func askCompilers(ctx context.Context, ld loaded) []string {
	told := make([]string, 2)
	var wg recovery.Group
	for i, q := range []struct{ name, language string }{{"CC", "c"}, {"CXX", "c++"}} {
		wg.Spawn(func() {
			told[i] = q.name + " version " + compilerVersion(ctx, ld, ld.env[q.name], q.language)
		})
	}
	wg.Wait()
	return told
}

func compilerVersion(ctx context.Context, ld loaded, command, language string) string {
	words := strings.Fields(command)
	if len(words) == 0 {
		return "none"
	}
	e := environment{vars: append(slices.Clone(ld.environ), "LC_ALL=C"), scoped: true}
	if _, err := e.lookPath(words[0]); err != nil {
		return "missing"
	}
	cmd := e.command(ctx, ld.dir, words[0], slices.Concat(words[1:], []string{"-###", "-x", language, "-c", "-"})...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return unknownCompiler
	}
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if i := slices.Index(fields, "version"); i >= 0 && i+1 < len(fields) && strings.IndexAny(fields[i+1], "0123456789") == 0 && !slices.ContainsFunc(fields[:i], func(f string) bool { return strings.HasSuffix(f, ":") }) {
			if strings.Contains(line, "experimental") {
				break
			}
			return strings.TrimSpace(line)
		}
	}
	return unknownCompiler
}

func (ld loaded) ownC(p *load.Package) bool {
	return p.Cgo && !p.Standard && (p.Module == nil || p.Module.Version == "" || ld.env["GOMODCACHE"] == "" || !under(p.Dir, ld.env["GOMODCACHE"]))
}

func cgoWords(ld loaded, versions []string) []string {
	var words []string
	if slices.ContainsFunc(versions, func(v string) bool { return strings.HasSuffix(v, " "+unknownCompiler) }) {
		words = append(words, "@"+unknownCompiler)
	}
	for _, name := range []string{"CGO_CPPFLAGS", "CGO_CFLAGS", "CGO_CXXFLAGS"} {
		words = append(words, strings.Fields(ld.env[name])...)
	}
	for _, kv := range ld.environ {
		if name, value, _ := strings.Cut(kv, "="); value != "" && slices.Contains(compilerPaths, name) {
			words = append(words, "@"+name)
		}
	}
	return words
}
