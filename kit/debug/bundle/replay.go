package bundle

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/debug"
)

var tools = map[string]string{"vxlint": "lint", "vxfmt": "fmt", "vxtest": "test"}

// Replay runs again with exe the command b records, in its directory and with its recorded environment, writing the new
// bundle to out; it warns on w when the input tree or the executable differ from the recorded run.
func Replay(ctx context.Context, b Bundle, exe, out string, environ []string, stdout, w io.Writer) (int, error) {
	m := b.Manifest
	if m == nil || len(m.Argv) == 0 {
		return 0, fmt.Errorf("%s has no manifest.json to replay", b.Dir)
	}
	args, err := replayArgs(m.Argv)
	if err != nil {
		return 0, err
	}
	if i := slices.IndexFunc(args, debug.Redacted); i >= 0 {
		return 0, fmt.Errorf("argument %q of the recorded run held a credential the manifest redacted: run it by hand", args[i])
	}
	if tree, _ := debug.TreeHash(m.Cwd); tree != m.TreeXXH3 {
		fmt.Fprintf(w, "vxc debug replay: the Go input tree of %s changed since the recorded run\n", m.Cwd)
	}
	if h := debug.FileHash(exe); m.Build.ExecutableXXH3 != "" && h != m.Build.ExecutableXXH3 {
		fmt.Fprintln(w, "vxc debug replay: this vxc is not the executable of the recorded run")
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = m.Cwd, replayEnv(environ, m.Env, out), stdout, w
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	return 0, err
}

func replayArgs(argv []string) ([]string, error) {
	name := strings.TrimSuffix(filepath.Base(argv[0]), ".exe")
	if name == "vxc" {
		return argv[1:], nil
	}
	if tool, ok := tools[name]; ok {
		return append([]string{tool}, argv[1:]...), nil
	}
	return nil, fmt.Errorf("a bundle of %s cannot be replayed on its own: replay the bundle of the command that started it", name)
}

func replayEnv(environ []string, recorded map[string]string, out string) []string {
	redacted := func(k string) bool { return debug.Redacted(recorded[k]) }
	env := slices.DeleteFunc(slices.Clone(environ), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return !redacted(k) && (debug.RecordsEnv(k) || strings.HasPrefix(k, "VXC_DEBUG"))
	})
	for k, v := range recorded {
		if k != "VXC_DEBUG_DIR" && k != "VXC_DEBUG_PARENT" && !redacted(k) {
			env = append(env, k+"="+v)
		}
	}
	if recorded["VXC_DEBUG"] == "" {
		env = append(env, "VXC_DEBUG=counters")
	}
	return append(env, "VXC_DEBUG_DIR="+out)
}
