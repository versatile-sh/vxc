package typed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
)

// Module is the module a package belongs to, as the go command reports it.
type Module struct {
	Path      string
	Version   string
	Dir       string
	GoVersion string
	Main      bool
	Replace   *Module
}

// Package is one node of the import graph: ID is unique (a test variant carries " [p.test]"), Imports holds IDs.
type Package struct {
	ID        string `json:"ImportPath"`
	Name      string
	Dir       string
	GoFiles   []string
	CgoFiles  []string
	Imports   []string
	ImportMap map[string]string
	ForTest   string
	DepOnly   bool
	Standard  bool
	Module    *Module
	Error     *struct{ Err string }
	Sums      []cache.Key `json:"-"`
}

// Path returns the import path without the test-variant suffix.
func (p *Package) Path() string {
	path, _, _ := strings.Cut(p.ID, " ")
	return path
}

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

// Loader turns patterns into the packages they match plus every dependency, in any order, with test variants.
type Loader interface {
	Load(ctx context.Context, dir string, patterns []string) (Env, []*Package, error)
}

// GoList is the Loader that runs the go command: one go env and one go list -e -deps -test -json.
type GoList struct {
	Tags []string
}

const listFields = "ImportPath,Name,Dir,GoFiles,CgoFiles,Imports,ImportMap,ForTest,DepOnly,Standard,Module,Error"

// Load runs go env and go list in dir.
func (g GoList) Load(ctx context.Context, dir string, patterns []string) (Env, []*Package, error) {
	env, err := g.Env(ctx, dir)
	if err != nil {
		return env, nil, err
	}
	pkgs, err := g.List(ctx, dir, patterns)
	return env, pkgs, err
}

// Env runs go env in dir.
func (g GoList) Env(ctx context.Context, dir string) (Env, error) {
	var env Env
	raw, err := goCmd(ctx, dir, "env", "-json", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT", "GOROOT", "GOMODCACHE", "GOMOD", "GOWORK")
	if err != nil {
		return env, err
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return env, fmt.Errorf("go env: %w", err)
	}
	env.Tags = g.Tags
	return env, nil
}

// List runs go list -e -deps -test in dir.
func (g GoList) List(ctx context.Context, dir string, patterns []string) ([]*Package, error) {
	args := []string{"list", "-e", "-deps", "-test", "-json=" + listFields}
	if len(g.Tags) > 0 {
		args = append(args, "-tags="+strings.Join(g.Tags, ","))
	}
	raw, err := goCmd(ctx, dir, append(args, patterns...)...)
	if err != nil {
		return nil, err
	}
	return decode(raw)
}

func decode(raw []byte) ([]*Package, error) {
	var out []*Package
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		p := new(Package)
		if err := dec.Decode(p); errors.Is(err, io.EOF) {
			return out, nil
		} else if err != nil {
			return nil, fmt.Errorf("go list output: %w", err)
		}
		out = append(out, p)
	}
}

func goCmd(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
