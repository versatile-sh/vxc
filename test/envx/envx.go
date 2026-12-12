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

// TempDir is the temporary directory of the scoped environment: TMPDIR or /tmp, and TMP, TEMP or USERPROFILE on Windows. It is "", which os.CreateTemp reads as the process default, when none is scoped.
func TempDir(ctx context.Context) string {
	env, scoped := From(ctx)
	return TempDirOf(env, scoped)
}

// TempDirOf is TempDir for an explicit environment.
func TempDirOf(env []string, scoped bool) string {
	if !scoped {
		return ""
	}
	return tempDir(env, runtime.GOOS)
}

func tempDir(env []string, goos string) string {
	if goos == "windows" {
		for _, k := range []string{"TMP", "TEMP", "USERPROFILE"} {
			if v, _ := Lookup(env, k); v != "" {
				return v
			}
		}
		if v, _ := Lookup(env, "SystemRoot"); v != "" {
			return filepath.Join(v, "Temp")
		}
		return `C:\Windows\Temp`
	}
	if v, _ := Lookup(env, "TMPDIR"); v != "" {
		return v
	}
	return "/tmp"
}

// LookPath resolves name against the PATH, and on Windows the PATHEXT, of env; with no scoped env it is exec.LookPath.
func LookPath(env []string, scoped bool, name string) (string, error) {
	if !scoped {
		return exec.LookPath(name)
	}
	return LookPathAs(env, runtime.GOOS, name)
}

// LookPathAs is LookPath for a scoped env as the named GOOS resolves it.
func LookPathAs(env []string, goos, name string) (string, error) { return lookPath(env, goos, name) }

func lookPath(env []string, goos, name string) (string, error) {
	windows := goos == "windows"
	sep, dirSep := ":", "/"
	if windows {
		sep, dirSep = ";", `\`
	}
	dirs := []string{""}
	if !strings.Contains(name, dirSep) && !(windows && strings.Contains(name, "/")) {
		path, _ := Lookup(env, "PATH")
		dirs = strings.Split(path, sep)
	}
	for _, d := range dirs {
		if !strings.Contains(name, dirSep) && d == "" {
			d = "."
		}
		for _, c := range candidates(env, windows, name) {
			p := c
			if d != "" {
				p = filepath.Join(d, c)
			}
			if st, err := os.Stat(p); err == nil && !st.IsDir() && (windows || st.Mode()&0o111 != 0) {
				return p, nil
			}
		}
	}
	return "", &exec.Error{Name: name, Err: exec.ErrNotFound}
}

func candidates(env []string, windows bool, name string) []string {
	if !windows {
		return []string{name}
	}
	list, _ := Lookup(env, "PATHEXT")
	if list == "" {
		list = ".COM;.EXE;.BAT;.CMD"
	}
	exts := strings.Split(strings.ToLower(list), ";")
	if slices.Contains(exts, strings.ToLower(filepath.Ext(name))) {
		return []string{name}
	}
	out := make([]string, 0, len(exts))
	for _, e := range exts {
		if e != "" {
			out = append(out, name+e)
		}
	}
	return out
}

// Command returns a command that runs name in dir from the PATH of the scoped environment and with it; with none it inherits the process environment.
// A name that is not on that PATH gives a command whose Start returns the not-found error.
func Command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	env, scoped := From(ctx)
	return CommandEnv(ctx, env, scoped, dir, name, args...)
}

// CommandEnv is Command with an explicit environment, scoped or not.
func CommandEnv(ctx context.Context, env []string, scoped bool, dir, name string, args ...string) *exec.Cmd {
	path, err := LookPath(env, scoped, name)
	if err != nil {
		return &exec.Cmd{Path: name, Args: append([]string{name}, args...), Dir: dir, Err: err}
	}
	return start(ctx, path, dir, scopedEnv(env, scoped), args)
}

func scopedEnv(env []string, scoped bool) []string {
	if !scoped {
		return nil
	}
	return slices.Clone(env)
}

func start(ctx context.Context, path, dir string, env, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir, cmd.Env = dir, env
	return cmd
}
