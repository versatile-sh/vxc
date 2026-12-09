package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/versatile-sh/vxc/kit/proc"
)

type listFailure struct {
	stderr string
}

func (e *listFailure) Error() string { return strings.TrimSpace(e.stderr) }

func listPatterns(ctx context.Context, dir string, tags, patterns []string) ([]string, string, error) {
	args := []string{"list", "-e", "-f", "{{.ImportPath}}"}
	if len(tags) > 0 {
		args = append(args, "-tags="+strings.Join(tags, ","))
	}
	cmd := exec.CommandContext(ctx, "go", append(args, patterns...)...)
	var out, errOut bytes.Buffer
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &out, &errOut
	err := proc.Run(cmd)
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit):
		return nil, "", &listFailure{stderr: errOut.String()}
	case err != nil:
		return nil, "", err
	}
	paths := strings.Fields(out.String())
	if len(paths) == 0 {
		return nil, "", &listFailure{stderr: errOut.String() + "no packages to test\n"}
	}
	return paths, errOut.String(), nil
}

func loadFailed(err error, stderr io.Writer) int {
	var lf *listFailure
	if errors.As(err, &lf) {
		fmt.Fprint(stderr, lf.stderr)
		return 1
	}
	fmt.Fprintln(stderr, "vxtest:", err)
	return 2
}
