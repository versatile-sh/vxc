package typed

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func memoEnv(ctx context.Context, cacheDir, dir string, environ []string, run func(context.Context, string) (Env, error)) (Env, error) {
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
	if environ == nil {
		environ = os.Environ()
	}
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
