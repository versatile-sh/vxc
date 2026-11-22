package source

import (
	"bytes"
	"errors"
	"fmt"
	"go/build"
	"go/build/constraint"
	"slices"
	"strings"
)

var (
	knownOS = set("aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js", "linux", "nacl",
		"netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows", "zos")
	unixOS = set("aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "linux", "netbsd",
		"openbsd", "solaris")
	knownArch = set("386", "amd64", "amd64p32", "arm", "armbe", "arm64", "arm64be", "loong64", "mips", "mipsle",
		"mips64", "mips64le", "mips64p32", "mips64p32le", "ppc", "ppc64", "ppc64le", "riscv", "riscv64", "s390",
		"s390x", "sparc", "sparc64", "wasm")
	byteOrderMark      = []byte{0xef, 0xbb, 0xbf}
	goBuildPrefix      = []byte("//go:build")
	plusBuildWord      = []byte("+build")
	slashSlash         = []byte("//")
	slashStar          = []byte("/*")
	starSlash          = []byte("*/")
	errMultipleGoBuild = errors.New("multiple //go:build comments")
)

func set(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

func matchTag(ctx *build.Context, name string) bool {
	switch {
	case ctx.CgoEnabled && name == "cgo",
		name == ctx.GOOS || name == ctx.GOARCH || name == ctx.Compiler,
		ctx.GOOS == "android" && name == "linux",
		ctx.GOOS == "illumos" && name == "solaris",
		ctx.GOOS == "ios" && name == "darwin",
		name == "unix" && unixOS[ctx.GOOS]:
		return true
	}
	if name == "boringcrypto" {
		name = "goexperiment.boringcrypto"
	}
	return slices.Contains(ctx.BuildTags, name) || slices.Contains(ctx.ToolTags, name) || slices.Contains(ctx.ReleaseTags, name)
}

func goodName(ctx *build.Context, name string) bool {
	name, _, _ = strings.Cut(name, ".")
	i := strings.Index(name, "_")
	if i < 0 {
		return true
	}
	l := strings.Split(name[i:], "_")
	if n := len(l); n > 0 && l[n-1] == "test" {
		l = l[:n-1]
	}
	n := len(l)
	if n >= 2 && knownOS[l[n-2]] && knownArch[l[n-1]] {
		return matchTag(ctx, l[n-1]) && matchTag(ctx, l[n-2])
	}
	if n >= 1 && (knownOS[l[n-1]] || knownArch[l[n-1]]) {
		return matchTag(ctx, l[n-1])
	}
	return true
}

func goodHeader(ctx *build.Context, src []byte) (bool, error) {
	content, goBuild, err := header(bytes.TrimPrefix(src, byteOrderMark))
	if err != nil {
		return false, err
	}
	eval := func(x constraint.Expr) bool { return x.Eval(func(tag string) bool { return matchTag(ctx, tag) }) }
	if goBuild != nil {
		x, err := constraint.Parse(string(goBuild))
		if err != nil {
			return false, fmt.Errorf("parsing //go:build line: %w", err)
		}
		return eval(x), nil
	}
	ok := true
	for len(content) > 0 {
		var line []byte
		line, content = nextLine(content)
		line = bytes.TrimSpace(line)
		if !bytes.HasPrefix(line, slashSlash) || !bytes.Contains(line, plusBuildWord) || !constraint.IsPlusBuild(string(line)) {
			continue
		}
		if x, err := constraint.Parse(string(line)); err == nil && !eval(x) {
			ok = false
		}
	}
	return ok, nil
}

func nextLine(p []byte) (line, rest []byte) {
	if i := bytes.IndexByte(p, '\n'); i >= 0 {
		return p[:i], p[i+1:]
	}
	return p, nil
}

func isGoBuild(line []byte) bool {
	if !bytes.HasPrefix(line, goBuildPrefix) {
		return false
	}
	rest := bytes.TrimSpace(line)[len(goBuildPrefix):]
	return len(rest) == 0 || len(bytes.TrimSpace(rest)) < len(rest)
}

func header(content []byte) (trimmed, goBuild []byte, err error) {
	end := 0
	p := content
	ended := false
	inStar := false
lines:
	for len(p) > 0 {
		var line []byte
		line, p = nextLine(p)
		line = bytes.TrimSpace(line)
		if len(line) == 0 && !ended {
			end = len(content) - len(p)
			continue lines
		}
		if !bytes.HasPrefix(line, slashSlash) {
			ended = true
		}
		if !inStar && isGoBuild(line) {
			if goBuild != nil {
				return nil, nil, errMultipleGoBuild
			}
			goBuild = line
		}
		for len(line) > 0 {
			if inStar {
				i := bytes.Index(line, starSlash)
				if i < 0 {
					continue lines
				}
				inStar = false
				line = bytes.TrimSpace(line[i+len(starSlash):])
				continue
			}
			if bytes.HasPrefix(line, slashSlash) {
				continue lines
			}
			if !bytes.HasPrefix(line, slashStar) {
				break lines
			}
			inStar = true
			line = bytes.TrimSpace(line[len(slashStar):])
		}
	}
	return content[:end], goBuild, nil
}
