package gocmd

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type cTool struct {
	name, lang string
	unix, bsd  string
}

var cTools = []cTool{{"CC", "c", "gcc", "clang"}, {"CXX", "c++", "g++", "clang++"}, {"FC", "f95", "gfortran", "gfortran"}}

var clangOS = []string{"darwin", "ios", "freebsd", "openbsd"}

func compilerIDs(ctx context.Context, c Call, env Env) ([]string, bool) {
	lines := goEnvLines(c.Environ, env.GOROOT)
	var out []string
	for _, t := range cTools {
		v := toolSetting(c.Environ, lines, t.name)
		if v == "" {
			v = t.unix
			if slices.Contains(clangOS, env.GOOS) {
				v = t.bsd
			}
		}
		if strings.ContainsAny(v, `"'`) {
			return nil, false
		}
		id, ok := compilerID(ctx, c, strings.Fields(v)[0], t.lang)
		if !ok {
			return nil, false
		}
		out = append(out, t.name, v, id)
	}
	return out, true
}

func toolSetting(environ, lines []string, name string) string {
	if v := value(environ, name); v != "" {
		return v
	}
	for _, l := range lines[len(environ):] {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), name+"="); ok && v != "" {
			return v
		}
	}
	return ""
}

func compilerID(ctx context.Context, c Call, name, lang string) (string, bool) {
	exe := name
	if !strings.ContainsRune(name, filepath.Separator) {
		found, err := lookName(value(c.Environ, "PATH"), name)
		if err != nil {
			return "missing", true
		}
		exe = found
	}
	if _, err := os.Stat(exe); err != nil {
		return "missing", true
	}
	cmd := exec.CommandContext(ctx, "cc")
	cmd.Path, cmd.Err = exe, nil
	cmd.Args = []string{exe, "-###", "-x", lang, "-c", "-"}
	cmd.Dir, cmd.Env = c.Dir, append(c.Environ[:len(c.Environ):len(c.Environ)], "LC_ALL=C")
	raw, err := cmd.CombinedOutput()
	if err != nil {
		return "", false
	}
	for line := range bytes.Lines(raw) {
		fields := strings.Fields(string(line))
		for i, f := range fields {
			if strings.HasSuffix(f, ":") {
				break
			}
			if f == "version" && i < len(fields)-1 && fields[i+1] != "" && fields[i+1][0] >= '0' && fields[i+1][0] <= '9' {
				v := strings.TrimRight(string(line), "\r\n")
				return v, !strings.Contains(v, "experimental")
			}
		}
	}
	return "", false
}
