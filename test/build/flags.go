package build

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// PackageFlags are go's per-package build flag values (-gcflags, -asmflags, -ldflags) in command-line order, each
// "pattern=args" or "args" for the command-line packages; for a package the last value that matches wins.
type PackageFlags []string

type flagValue struct {
	pattern string
	scoped  bool
	args    []string
	raw     string
}

func (f PackageFlags) parse() ([]flagValue, error) {
	out := make([]flagValue, 0, len(f))
	for _, v := range f {
		v = strings.TrimSpace(v)
		fv := flagValue{args: []string{}}
		if v != "" && !strings.HasPrefix(v, "-") {
			i := strings.IndexByte(v, '=')
			if i <= 0 || v[0] == '\'' || v[0] == '"' {
				return nil, fmt.Errorf("%w: build flag value %q", ErrUnsupported, v)
			}
			fv.pattern, fv.scoped, v = strings.TrimSpace(v[:i]), true, v[i+1:]
		}
		args, err := splitArgs(v)
		if err != nil {
			return nil, err
		}
		if args != nil {
			fv.args = args
		}
		fv.raw = v
		out = append(out, fv)
	}
	return out, nil
}

// For returns the arguments the last value matching the tested package p, run from cwd, gives it: a value without a
// pattern always matches, as the tested package is on the command line.
func (f PackageFlags) For(p Package, cwd string) ([]string, error) {
	vals, err := f.parse()
	if err != nil {
		return nil, err
	}
	var args []string
	for _, v := range vals {
		if v.pattern == "work" || v.pattern == "tool" {
			return nil, fmt.Errorf("%w: build flag pattern %q", ErrUnsupported, v.pattern)
		}
		if !v.scoped || matchPackage(v.pattern, cwd, p.ImportPath, p.Dir) {
			args = v.args
		}
	}
	return args, nil
}

func (f PackageFlags) listed(name, cwd, dir string, cmdline []string) ([]string, error) {
	vals, err := f.parse()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, v := range vals {
		if !v.scoped {
			for _, p := range cmdline {
				out = append(out, "-"+name+"="+p+"="+v.raw)
			}
			continue
		}
		pattern := v.pattern
		if RelativePattern(pattern) {
			rel, err := filepath.Rel(dir, filepath.Join(cwd, pattern))
			if err != nil {
				return nil, fmt.Errorf("%w: build flag pattern %q", ErrUnsupported, pattern)
			}
			if pattern = filepath.ToSlash(rel); pattern != "." && pattern != ".." && !strings.HasPrefix(pattern, "../") {
				pattern = "./" + pattern
			}
		}
		out = append(out, "-"+name+"="+pattern+"="+v.raw)
	}
	return out, nil
}

// RelativePattern reports whether a build flag pattern names directories relative to the working directory.
func RelativePattern(p string) bool {
	return p == "." || p == ".." || strings.HasPrefix(p, "./") || strings.HasPrefix(p, "../")
}

func matchPackage(pattern, cwd, importPath, dir string) bool {
	switch {
	case RelativePattern(pattern):
		return matchDir(pattern, cwd, dir)
	case pattern == "all":
		return true
	case pattern == "std", pattern == "cmd":
		return false
	}
	return wildcard(pattern).MatchString(importPath) && !hiddenVendor(pattern, importPath)
}

func matchDir(pattern, cwd, dir string) bool {
	elems := strings.Split(pattern, "/")
	fixed := len(elems)
	if i := slices.IndexFunc(elems, func(e string) bool { return strings.Contains(e, "...") }); i >= 0 {
		fixed = i
	}
	root := filepath.Join(cwd, filepath.FromSlash(strings.Join(elems[:fixed], "/")))
	if fixed == len(elems) {
		return dir == root
	}
	rest, ok := below(root, filepath.Clean(dir))
	return ok && wildcard(strings.Join(elems[fixed:], "/")).MatchString(rest)
}

func below(root, dir string) (string, bool) {
	if dir == root {
		return ".", true
	}
	rest, ok := strings.CutPrefix(dir, strings.TrimSuffix(root, string(filepath.Separator))+string(filepath.Separator))
	return filepath.ToSlash(rest), ok
}

func wildcard(pattern string) *regexp.Regexp {
	re := strings.ReplaceAll(regexp.QuoteMeta(pattern), `\.\.\.`, `.*`)
	if strings.HasSuffix(re, `/.*`) {
		re = strings.TrimSuffix(re, `/.*`) + `(/.*)?`
	}
	return regexp.MustCompile(`^` + re + `$`)
}

func hiddenVendor(pattern, importPath string) bool {
	if !strings.Contains(pattern, "...") || strings.Contains(pattern, "vendor") {
		return false
	}
	return strings.HasPrefix(importPath, "vendor/") || strings.Contains(importPath, "/vendor/")
}

var errQuote = errors.New("unterminated quote")

func splitArgs(s string) ([]string, error) {
	var out []string
	for {
		s = strings.TrimLeft(s, " \t\n\r")
		if s == "" {
			return out, nil
		}
		if q := s[0]; q == '\'' || q == '"' {
			end := strings.IndexByte(s[1:], q)
			if end < 0 {
				return nil, fmt.Errorf("%w: %w", ErrUnsupported, errQuote)
			}
			out = append(out, s[1:1+end])
			s = s[2+end:]
			continue
		}
		end := strings.IndexAny(s, " \t\n\r")
		if end < 0 {
			return append(out, s), nil
		}
		out = append(out, s[:end])
		s = s[end:]
	}
}

func (in Instrument) trimRewrite(p Package, importPath string) string {
	if !in.Trimpath {
		return ""
	}
	if p.ModuleVersion != "" {
		importPath = strings.Replace(importPath, p.ModulePath, p.ModulePath+"@"+p.ModuleVersion, 1)
	}
	return p.Dir + "=>" + importPath + ";"
}
