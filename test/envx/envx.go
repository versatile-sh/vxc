// Package envx carries an explicit process environment through a context, so in-process callers never change os.Environ.
package envx

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type key struct{}

// With returns a context that scopes every child process and environment read of the callee to env.
func With(ctx context.Context, env []string) context.Context {
	return context.WithValue(ctx, key{}, slices.Clone(env))
}

// From returns the environment scoped by With and whether one was set.
func From(ctx context.Context) ([]string, bool) {
	env, ok := ctx.Value(key{}).([]string)
	return env, ok
}

// Lookup returns the last value of key in env, as exec does.
func Lookup(env []string, name string) (string, bool) {
	for _, kv := range slices.Backward(env) {
		if k, v, _ := strings.Cut(kv, "="); k == name {
			return v, true
		}
	}
	return "", false
}

// LookPath resolves name against the PATH of env; with no scoped env or on Windows it is exec.LookPath.
func LookPath(env []string, scoped bool, name string) (string, error) {
	if !scoped || runtime.GOOS == "windows" || strings.ContainsRune(name, filepath.Separator) {
		return exec.LookPath(name)
	}
	path, _ := Lookup(env, "PATH")
	for _, d := range filepath.SplitList(path) {
		if d == "" {
			d = "."
		}
		p := filepath.Join(d, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", &exec.Error{Name: name, Err: exec.ErrNotFound}
}

// Command returns a command that runs name in dir from the PATH of the scoped environment and with it; with none it inherits the process environment.
func Command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	env, scoped := From(ctx)
	path, err := LookPath(env, scoped, name)
	if err != nil {
		path = name
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	if scoped {
		cmd.Env = slices.Clone(env)
	}
	return cmd
}
