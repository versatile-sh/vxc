package app

import (
	"path/filepath"
	"strings"
	"unicode"

	"github.com/versatile-sh/vxc/test/build"
)

func splitQuoted(s string) ([]string, bool) {
	var out []string
	for {
		s = strings.TrimLeftFunc(s, unicode.IsSpace)
		if s == "" {
			return out, true
		}
		var word strings.Builder
		var quote rune
		end := len(s)
		for i, r := range s {
			if quote == 0 && unicode.IsSpace(r) {
				end = i
				break
			}
			switch {
			case quote != 0 && r == quote:
				quote = 0
			case quote == 0 && (r == '"' || r == '\''):
				quote = r
			default:
				word.WriteRune(r)
			}
		}
		if quote != 0 {
			return nil, false
		}
		out = append(out, word.String())
		s = s[end:]
	}
}

func joinedFlags(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, _, has := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if takes, _ := goTestFlag(name); !has && takes && strings.HasPrefix(a, "-") && i+1 < len(args) {
			a += "=" + args[i+1]
			i++
		}
		out = append(out, a)
	}
	return out
}

func nativeInstrument(goflags string, cmdline []string, dir string, cmdPkgs []string, stripped bool) (build.Instrument, bool) {
	in := build.Instrument{Cwd: dir, Cmdline: cmdPkgs, KeepDebug: !stripped}
	env, ok := splitQuoted(goflags)
	if !ok {
		return in, false
	}
	for _, f := range append(env, joinedFlags(cmdline)...) {
		if !strings.HasPrefix(f, "-") {
			return in, false
		}
		name, val, has := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if !applyBuildFlag(&in, name, val, has, dir) {
			return in, false
		}
	}
	return in, true
}

func applyBuildFlag(in *build.Instrument, name, val string, has bool, dir string) bool {
	switch name {
	case "tags":
		in.Tags = strings.FieldsFunc(val, func(r rune) bool { return r == ',' || r == ' ' })
		return has
	case "race", "trimpath":
		b, ok := boolValue(val)
		if has && val == "" || !ok {
			return false
		}
		if name == "race" {
			in.Race = b
		} else {
			in.Trimpath = b
		}
		return true
	case "gcflags":
		in.Gcflags = append(in.Gcflags, val)
	case "asmflags":
		in.Asmflags = append(in.Asmflags, val)
	case "ldflags":
		in.Ldflags = append(in.Ldflags, val)
	case "pgo":
		in.PGO = pgoSetting(val, dir)
	case "mod":
		return has && val != "vendor"
	case "modcacherw", "modfile", "buildvcs":
		return true
	default:
		_, test := goTestFlags[name]
		return test
	}
	return has
}

func pgoSetting(val, dir string) string {
	switch {
	case val == "auto":
		return ""
	case val == "off" || val == "" || filepath.IsAbs(val):
		return val
	}
	return filepath.Join(dir, val)
}
