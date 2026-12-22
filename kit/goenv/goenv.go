// Package goenv names the environment the go command runs in: its variables, its env file, the binary, the version managers
// and the module files above a directory.
package goenv

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// File is the env file `go env -w` writes, override when it is set, or "" without a user configuration directory.
func File(override string) string {
	if override != "" {
		return override
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(cfg, "go", "env")
}

// ModCache is the module cache the go command uses under the variables get answers for and its env file.
func ModCache(get func(string) string) string {
	data, _ := os.ReadFile(filepath.Clean(File(get("GOENV"))))
	value := func(name string) string { return setting(get(name), string(data), name) }
	if dir := value("GOMODCACHE"); dir != "" {
		return dir
	}
	path := value("GOPATH")
	if path == "" {
		path = build.Default.GOPATH
	}
	if list := filepath.SplitList(path); len(list) > 0 {
		return filepath.Join(list[0], "pkg", "mod")
	}
	return ""
}

func setting(set, file, name string) string {
	if set != "" {
		return set
	}
	for line := range strings.Lines(file) {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && k == name {
			set = v
		}
	}
	return set
}

func sdkEnv(goBin, goroot string) string {
	if goroot == "" {
		if real, err := filepath.EvalSymlinks(goBin); err == nil {
			goroot = filepath.Dir(filepath.Dir(real))
		}
	}
	data, _ := os.ReadFile(filepath.Clean(filepath.Join(goroot, "go.env")))
	return string(data)
}

// Key is a hash of everything `go env` answers from when it runs in dir under environ, or false when the go command is not
// found.
func Key(dir string, environ []string) (string, bool) {
	vars := map[string]string{}
	var kept []string
	for _, kv := range environ {
		k, v, _ := strings.Cut(kv, "=")
		vars[k] = v
		if slices.ContainsFunc(envPrefixes, func(p string) bool { return strings.HasPrefix(k, p) }) || slices.Contains(envNames, k) {
			kept = append(kept, kv)
		}
	}
	slices.Sort(kept)
	var b bytes.Buffer
	write(&b, kept...)
	goBin, err := lookIn(vars["PATH"])
	if err != nil {
		return "", false
	}
	fi, err := os.Stat(goBin)
	if err != nil {
		return "", false
	}
	write(&b, goBin, fmt.Sprint(fi.Size(), fi.ModTime().UnixNano()))
	file := File(vars["GOENV"])
	data, _ := os.ReadFile(filepath.Clean(file))
	write(&b, file, string(data), sdkEnv(goBin, setting(vars["GOROOT"], string(data), "GOROOT")))
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	write(&b, abs)
	for d := abs; ; d = filepath.Dir(d) {
		for _, name := range envFiles {
			if data, err := os.ReadFile(filepath.Clean(filepath.Join(d, name))); err == nil {
				write(&b, filepath.Join(d, name), string(data))
			}
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	if cfg, err := os.UserConfigDir(); err == nil {
		data, _ := os.ReadFile(filepath.Clean(filepath.Join(cfg, "mise", "config.toml")))
		write(&b, string(data))
	}
	sum := sha256.Sum256(b.Bytes())
	return hex.EncodeToString(sum[:]), true
}

var (
	envPrefixes = []string{"GO", "CGO_", "MISE_", "ASDF_"}
	envNames    = []string{"PATH", "HOME", "XDG_CONFIG_HOME", "CC", "CXX"}
	envFiles    = []string{"go.mod", "go.work", "mise.toml", ".mise.toml", "mise.local.toml", ".tool-versions", ".go-version", ".config/mise.toml"}
)

func lookIn(path string) (string, error) {
	for _, d := range filepath.SplitList(path) {
		p := filepath.Join(d, "go")
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

func write(b *bytes.Buffer, parts ...string) {
	for _, p := range parts {
		var n [binary.MaxVarintLen64]byte
		b.Write(n[:binary.PutUvarint(n[:], uint64(len(p)))])
		b.WriteString(p)
	}
}
