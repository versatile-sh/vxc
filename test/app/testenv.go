package app

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

func goTestEnv(environ []string, goroot, dir string) []string {
	path := ""
	for _, kv := range environ {
		if name, v, _ := strings.Cut(kv, "="); name == "PATH" || runtime.GOOS == "windows" && strings.EqualFold(name, "PATH") {
			path = v
		}
	}
	if goroot != "" {
		bin := filepath.Join(goroot, "bin")
		if path != "" {
			bin += string(os.PathListSeparator) + path
		}
		environ = append(environ, "PATH="+bin)
	}
	return append(environ, "PWD="+dir)
}

func wrapped(env environment, goEnv map[string]string) string {
	if slices.Contains(flagNames(goEnv["GOFLAGS"]), "exec") {
		return "-exec in GOFLAGS"
	}
	if goEnv["GOOS"] == runtime.GOOS && goEnv["GOARCH"] == runtime.GOARCH {
		return ""
	}
	name := "go_" + goEnv["GOOS"] + "_" + goEnv["GOARCH"] + "_exec"
	if _, err := env.lookPath(name); err != nil {
		return ""
	}
	return name
}

func flagNames(goflags string) []string {
	flags, ok := splitQuoted(goflags)
	if !ok {
		flags = strings.Fields(goflags)
	}
	names := make([]string, len(flags))
	for i, f := range flags {
		names[i], _, _ = strings.Cut(strings.TrimLeft(f, "-"), "=")
	}
	return names
}

var onlyGoFollows = []string{"asan", "compiler", "linkshared", "modfile", "msan", "overlay", "pkgdir", "toolexec"}

func flagForGo(goflags string) string {
	for _, name := range flagNames(goflags) {
		if slices.Contains(onlyGoFollows, name) {
			return name
		}
	}
	return ""
}
