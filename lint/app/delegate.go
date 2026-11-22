package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"os"
	"os/exec"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
)

type delegation struct {
	config  string
	linters []string
}

type golangciReport struct {
	Issues []struct {
		FromLinter, Text string
		Pos              struct {
			Filename     string
			Line, Column int
		}
	}
}

func startDelegate(ctx context.Context, d *delegation, root string) func() ([]port.Finding, error) {
	if d == nil || len(d.linters) == 0 {
		return func() ([]port.Finding, error) { return nil, nil }
	}
	bin, err := exec.LookPath("golangci-lint")
	if err != nil {
		return func() ([]port.Finding, error) {
			return nil, fmt.Errorf("%s enables %s, which vxlint does not run and golangci-lint is not installed to run; install it or pass -delegate=false", d.config, strings.Join(d.linters, ", "))
		}
	}
	cmd := exec.CommandContext(ctx, bin, "run", "--allow-parallel-runners", "-c", d.config, "--enable-only", strings.Join(d.linters, ","), "--output.json.path=stdout", "--show-stats=false", "--path-mode=abs", "--max-issues-per-linter=0", "--max-same-issues=0", "./...")
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	return func() ([]port.Finding, error) {
		err := <-done
		var ee *exec.ExitError
		if err != nil && (!errors.As(err, &ee) || ee.ExitCode() != 1) {
			return nil, fmt.Errorf("golangci-lint for %s: %w: %s", strings.Join(d.linters, ", "), err, bytes.TrimSpace(stderr.Bytes()))
		}
		var rep golangciReport
		if out := bytes.TrimSpace(stdout.Bytes()); len(out) > 0 {
			if err := json.Unmarshal(out, &rep); err != nil {
				return nil, fmt.Errorf("golangci-lint output: %w", err)
			}
		}
		cwd, _ := os.Getwd()
		found := make([]port.Finding, 0, len(rep.Issues))
		for _, is := range rep.Issues {
			found = append(found, port.Finding{Pos: token.Position{Filename: display(root, cwd, is.Pos.Filename), Line: is.Pos.Line, Column: is.Pos.Column}, Rule: is.FromLinter, Message: is.Text})
		}
		return found, nil
	}
}
