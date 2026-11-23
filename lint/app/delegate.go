package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/migrate"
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

var golangciVersion = regexp.MustCompile(`version v?(\d+)\.`)

func startDelegate(ctx context.Context, d *delegation, root string) func() ([]port.Finding, error) {
	if d == nil || len(d.linters) == 0 {
		return func() ([]port.Finding, error) { return nil, nil }
	}
	done := make(chan delegated, 1)
	go func() { done <- runDelegate(ctx, d, root) }()
	return func() ([]port.Finding, error) {
		r := <-done
		return r.found, r.err
	}
}

type delegated struct {
	found []port.Finding
	err   error
}

func runDelegate(ctx context.Context, d *delegation, root string) delegated {
	fail := func(err error) delegated {
		return delegated{err: fmt.Errorf("golangci-lint for %s: %w", strings.Join(d.linters, ", "), err)}
	}
	bin, err := exec.LookPath("golangci-lint")
	if err != nil {
		return delegated{err: fmt.Errorf("%s enables %s, which vxlint does not run and golangci-lint is not installed to run; install it or pass -delegate=false", d.config, strings.Join(d.linters, ", "))}
	}
	out, err := exec.CommandContext(ctx, bin, "--version").Output()
	m := golangciVersion.FindSubmatch(out)
	if err != nil {
		return fail(fmt.Errorf("cannot read its version: %w", err))
	}
	if m == nil {
		return fail(fmt.Errorf("cannot read its version from %q", bytes.TrimSpace(out)))
	}
	v2 := string(m[1]) != "1"
	cfg, err := delegateSource(ctx, bin, d.config, v2)
	if err != nil {
		return fail(err)
	}
	data, err := migrate.DelegateConfig(cfg, d.linters)
	if err != nil {
		return fail(err)
	}
	tmp, err := tempConfig(filepath.Dir(d.config), data)
	if err != nil {
		return fail(err)
	}
	defer os.Remove(tmp)
	args := []string{"run", "-c", tmp, "--max-issues-per-linter=0", "--max-same-issues=0"}
	if v2 {
		args = append(args, "--allow-parallel-runners", "--output.json.path=stdout", "--show-stats=false", "--path-mode=abs")
	} else {
		args = append(args, "--allow-parallel-runners", "--out-format=json")
	}
	cmd := exec.CommandContext(ctx, bin, append(args, "./...")...)
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	var ee *exec.ExitError
	if err != nil && (!errors.As(err, &ee) || ee.ExitCode() != 1) {
		return fail(fmt.Errorf("%w: %s", err, bytes.TrimSpace(stderr.Bytes())))
	}
	var rep golangciReport
	if raw := bytes.TrimSpace(stdout.Bytes()); len(raw) > 0 {
		if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&rep); err != nil {
			return fail(fmt.Errorf("output: %w", err))
		}
	}
	cwd, _ := os.Getwd()
	found := make([]port.Finding, 0, len(rep.Issues))
	for _, is := range rep.Issues {
		file := is.Pos.Filename
		if !filepath.IsAbs(file) {
			file = filepath.Join(root, file)
		}
		found = append(found, port.Finding{Pos: token.Position{Filename: display(root, cwd, file), Line: is.Pos.Line, Column: is.Pos.Column}, Rule: is.FromLinter, Message: is.Text})
	}
	return delegated{found: found}
}

func delegateSource(ctx context.Context, bin, config string, v2 bool) (map[string]any, error) {
	cfg, err := migrate.Read(config)
	switch {
	case err != nil:
		return nil, err
	case migrate.V2(cfg) == v2:
		return cfg, nil
	case !v2:
		return nil, fmt.Errorf("%s is a version 2 config and the golangci-lint on PATH is version 1", config)
	}
	dir, err := os.MkdirTemp("", "vxlint-golangci-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, filepath.Base(config))
	src, err := os.ReadFile(filepath.Clean(config))
	if err == nil {
		err = os.WriteFile(tmp, src, 0o600)
	}
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, bin, "migrate", "-c", tmp, "--skip-validation")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("converting %s to version 2: %w: %s", config, err, bytes.TrimSpace(out))
	}
	return migrate.Read(tmp)
}

func tempConfig(dir string, data []byte) (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	path := filepath.Join(dir, ".vxlint-delegate-"+hex.EncodeToString(b[:])+".yml")
	return path, os.WriteFile(path, data, 0o600)
}
