package typed

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func readOverlay(goFlags, cwd string) map[string]string {
	flags, err := splitGoFlags(goFlags)
	if err != nil {
		return nil
	}
	var file string
	for _, f := range flags {
		if v, ok := strings.CutPrefix("-"+strings.TrimLeft(f, "-"), "-overlay="); ok {
			file = v
		}
	}
	if file == "" {
		return nil
	}
	abs := func(p string) string {
		if p == "" || filepath.IsAbs(p) {
			return filepath.Clean(p)
		}
		return filepath.Join(cwd, p)
	}
	raw, err := os.ReadFile(abs(file))
	if err != nil {
		return nil
	}
	var o struct{ Replace map[string]string }
	if json.Unmarshal(raw, &o) != nil {
		return nil
	}
	out := make(map[string]string, len(o.Replace))
	for from, to := range o.Replace {
		if to != "" {
			to = abs(to)
		}
		out[abs(from)] = to
	}
	return out
}

func splitGoFlags(s string) ([]string, error) {
	var out []string
	space := func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }
	for len(s) > 0 {
		for len(s) > 0 && space(s[0]) {
			s = s[1:]
		}
		if len(s) == 0 {
			break
		}
		if q := s[0]; q == '"' || q == '\'' {
			end := strings.IndexByte(s[1:], q)
			if end < 0 {
				return nil, errors.New("unterminated quote in GOFLAGS")
			}
			out = append(out, s[1:1+end])
			s = s[end+2:]
			continue
		}
		i := 0
		for i < len(s) && !space(s[i]) {
			i++
		}
		out = append(out, s[:i])
		s = s[i:]
	}
	return out, nil
}

func workdirOr(dir string) string {
	if dir != "" {
		return dir
	}
	wd, _ := os.Getwd()
	return wd
}

func (n *node) readSource(name string) ([]byte, error) {
	if to, ok := n.g.opts.overlay[filepath.Clean(name)]; ok && !n.root {
		if to == "" {
			return nil, os.ErrNotExist
		}
		name = to
	}
	return os.ReadFile(filepath.Clean(name))
}
