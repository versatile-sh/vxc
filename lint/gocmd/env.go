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
func MemoEnv(ctx context.Context, cacheDir, dir string, environ []string, run func(context.Context, string) (Env, error)) (Env, error) {
	key, ok := envKey(dir, environ)
	if !ok || cacheDir == "" {
		return run(ctx, dir)
	}
	file := filepath.Join(cacheDir, "env", key)
	if raw, err := os.ReadFile(filepath.Clean(file)); err == nil {
		var env Env
		if json.Unmarshal(raw, &env) == nil {
			return env, nil
		}
	}
	env, err := run(ctx, dir)
	if err != nil {
		return env, err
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

func envKey(dir string, environ []string) (string, bool) {
	sum, ok := envSum(dir, environ)
	if !ok {
		return "", false
	}
	return hex.EncodeToString(sum[:]), true
}

func envSum(dir string, environ []string) ([sha256.Size]byte, bool) {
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
	fi, err := os.Stat(goBin)
	if err != nil {
		return [sha256.Size]byte{}, false
	}
	write(&b, goBin, fmt.Sprint(fi.Size(), fi.ModTime().UnixNano()))
	goenv := vars["GOENV"]
	if goenv == "" {
		if cfg, err := os.UserConfigDir(); err == nil {
			goenv = filepath.Join(cfg, "go", "env")
		}
	}
	data, _ := os.ReadFile(filepath.Clean(goenv))
	write(&b, goenv, string(data))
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

var (
	envPrefixes = []string{"GO", "CGO_", "MISE_", "ASDF_", "PKG_CONFIG"}
	envNames    = []string{"PATH", "HOME", "XDG_CONFIG_HOME", "CC", "CXX", "FC", "AR", "CPATH", "C_INCLUDE_PATH", "CPLUS_INCLUDE_PATH", "LIBRARY_PATH"}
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
