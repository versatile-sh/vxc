// Package gocmd keeps the answers of the go command: go env, and the output of go list, reused while nothing the go
// command reads for them changed, so a run over an unchanged tree starts no go process.
package gocmd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/port"
)

// Env is the build environment a load ran under; every field is part of every cache key.
type Env struct {
	GoVersion  string `json:"GOVERSION"`
	GOOS       string `json:"GOOS"`
	GOARCH     string `json:"GOARCH"`
	CgoEnabled string `json:"CGO_ENABLED"`
	GoFlags    string `json:"GOFLAGS"`
	Experiment string `json:"GOEXPERIMENT"`
	GOROOT     string `json:"GOROOT"`
	ModCache   string `json:"GOMODCACHE"`
	GoMod      string `json:"GOMOD"`
	GoWork     string `json:"GOWORK"`
	Tags       []string
}

// EnvArgs are the arguments of the go env call whose answer is an Env.
var EnvArgs = []string{"env", "-json", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT", "GOROOT", "GOMODCACHE", "GOMOD", "GOWORK"}

// RunEnv runs go env in dir under environ, the process environment when nil.
func RunEnv(ctx context.Context, dir string, environ []string) (Env, error) {
	var env Env
	cmd := exec.CommandContext(ctx, "go", EnvArgs...)
	cmd.Dir, cmd.Env = dir, environ
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		return env, fmt.Errorf("go env: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return env, fmt.Errorf("go env: %w", err)
	}
	return env, nil
}

// MemoEnv returns the go env answer kept in cacheDir while nothing go env reads changed, or calls run and keeps its answer.
// It keeps one only when now is set and the go on PATH is the go of the GOROOT it reports, not a wrapper, shim or switch.
func MemoEnv(ctx context.Context, cacheDir string, now port.Clock, dir string, environ []string, run func(context.Context, string) (Env, error)) (Env, error) {
	if now == nil || cacheDir == "" {
		return run(ctx, dir)
	}
	settled := now().Add(-cache.RacyWindow)
	sum, ok := envSum(dir, environ, settled)
	if !ok {
		return run(ctx, dir)
	}
	return memoEnv(ctx, cacheDir, dir, environ, sum, settled, run)
}

func memoEnv(ctx context.Context, cacheDir, dir string, environ []string, sum [sha256.Size]byte, settled time.Time, run func(context.Context, string) (Env, error)) (Env, error) {
	file := filepath.Join(cacheDir, "env", hex.EncodeToString(sum[:]))
	if raw, err := os.ReadFile(filepath.Clean(file)); err == nil {
		var env Env
		if json.Unmarshal(raw, &env) == nil && sameToolchain(env, environ) {
			return env, nil
		}
	}
	env, err := run(ctx, dir)
	if err != nil {
		return env, err
	}
	if again, ok := envSum(dir, environ, settled); !ok || again != sum || !sameToolchain(env, environ) {
		return env, nil
	}
	if raw, err := json.Marshal(env); err == nil && os.MkdirAll(filepath.Dir(file), 0o750) == nil {
		if tmp, err := os.CreateTemp(filepath.Dir(file), "tmp-"); err == nil {
			_, werr := tmp.Write(raw)
			if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), file) != nil {
				_ = os.Remove(tmp.Name())
			}
		}
	}
	return env, nil
}

func envSum(dir string, environ []string, settled time.Time) ([sha256.Size]byte, bool) {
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
		return [sha256.Size]byte{}, false
	}
	stat, ok := cache.StatKey(goBin, settled)
	if !ok {
		return [sha256.Size]byte{}, false
	}
	write(&b, goBin, string(stat))
	if vars["CC"] == "" {
		for _, name := range defaultCCs {
			found, _ := lookName(vars["PATH"], name)
			real, _ := filepath.EvalSymlinks(found)
			key, _ := cache.StatKey(real, settled)
			write(&b, name, found, real, string(key))
		}
	}
	goenv := goenvFile(vars["GOENV"])
	user, _ := os.ReadFile(filepath.Clean(goenv))
	root := toolRoot(vars, string(user), goBin)
	if root == "" {
		return [sha256.Size]byte{}, false
	}
	write(&b, goenv, string(user), root)
	for _, name := range rootFiles {
		data, _ := os.ReadFile(filepath.Clean(filepath.Join(root, name)))
		write(&b, name, string(data))
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return [sha256.Size]byte{}, false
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
	return sha256.Sum256(b.Bytes()), true
}

var rootFiles = []string{"go.env", "VERSION"}

func toolRoot(vars map[string]string, user, goBin string) string {
	if root := vars["GOROOT"]; root != "" {
		return filepath.Clean(root)
	}
	for line := range strings.Lines(user) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "GOROOT="); ok && v != "" {
			return filepath.Clean(v)
		}
	}
	real, err := filepath.EvalSymlinks(goBin)
	if err != nil {
		return ""
	}
	return filepath.Dir(filepath.Dir(real))
}

func goEnvLines(environ []string, goroot string) []string {
	user, _ := os.ReadFile(filepath.Clean(goenvFile(value(environ, "GOENV"))))
	shipped, _ := os.ReadFile(filepath.Clean(filepath.Join(goroot, "go.env")))
	return slices.Concat(environ, strings.Split(string(user), "\n"), strings.Split(string(shipped), "\n"))
}

func goenvFile(named string) string {
	if named != "" {
		return named
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(cfg, "go", "env")
}

var (
	envPrefixes = []string{"GO", "CGO_", "MISE_", "ASDF_", "PKG_CONFIG"}
	envNames    = []string{"PATH", "HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "CC", "CXX", "FC", "AR", "CPATH", "C_INCLUDE_PATH", "CPLUS_INCLUDE_PATH", "LIBRARY_PATH"}
	envFiles    = []string{"go.mod", "go.work", "mise.toml", ".mise.toml", "mise.local.toml", "mise.lock", "mise.local.lock", ".tool-versions", ".go-version", ".config/mise.toml", ".config/mise.lock"}
)

var defaultCCs = []string{"gcc", "clang"}

func lookIn(path string) (string, error) { return lookName(path, "go") }

func lookName(path, name string) (string, error) {
	for _, d := range filepath.SplitList(path) {
		p := filepath.Join(d, name)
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
