package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/versatile-sh/vxc/test/envx"
)

// WithEnv returns a context that makes Test, and every child it starts, use env ("KEY=value" entries) instead of the process environment, which it never reads or changes.
func WithEnv(ctx context.Context, env []string) context.Context { return envx.With(ctx, env) }

type environment struct {
	vars   []string
	scoped bool
}

func envFrom(ctx context.Context) environment {
	vars, scoped := envx.From(ctx)
	return environment{vars: vars, scoped: scoped}
}

func (e environment) list() []string {
	if !e.scoped {
		return os.Environ()
	}
	return slices.Clone(e.vars)
}

func (e environment) lookup(key string) (string, bool) {
	if !e.scoped {
		return os.LookupEnv(key)
	}
	return envx.Lookup(e.vars, key)
}

func (e environment) get(key string) string {
	v, _ := e.lookup(key)
	return v
}

func (e environment) fn() func(string) string { return e.get }

func environ(ctx context.Context) []string { return envFrom(ctx).list() }

func getenv(ctx context.Context, key string) string { return envFrom(ctx).get(key) }

func lookupEnv(ctx context.Context, key string) (string, bool) { return envFrom(ctx).lookup(key) }

func (e environment) userCacheDir() (string, error) {
	if !e.scoped {
		return os.UserCacheDir()
	}
	switch runtime.GOOS {
	case "windows":
		if d := e.get("LocalAppData"); d != "" {
			return d, nil
		}
	case "darwin":
		if d := e.get("HOME"); d != "" {
			return filepath.Join(d, "Library", "Caches"), nil
		}
	default:
		if d := e.get("XDG_CACHE_HOME"); filepath.IsAbs(d) {
			return d, nil
		}
		if d := e.get("HOME"); d != "" {
			return filepath.Join(d, ".cache"), nil
		}
	}
	return os.UserCacheDir()
}

func (e environment) userConfigDir() (string, error) {
	if !e.scoped {
		return os.UserConfigDir()
	}
	switch runtime.GOOS {
	case "windows":
		if d := e.get("AppData"); d != "" {
			return d, nil
		}
	case "darwin":
		if d := e.get("HOME"); d != "" {
			return filepath.Join(d, "Library", "Application Support"), nil
		}
	default:
		if d := e.get("XDG_CONFIG_HOME"); filepath.IsAbs(d) {
			return d, nil
		}
		if d := e.get("HOME"); d != "" {
			return filepath.Join(d, ".config"), nil
		}
	}
	return os.UserConfigDir()
}

func (e environment) lookPath(name string) (string, error) {
	return envx.LookPath(e.vars, e.scoped, name)
}

func (e environment) command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	path, err := e.lookPath(name)
	if err != nil {
		path = name
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir, cmd.Env = dir, e.list()
	return cmd
}

func command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	return envFrom(ctx).command(ctx, dir, name, args...)
}
