package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	vxcLint   = "github.com/versatile-sh/vxc/lint/"
	vxcNative = vxcLint + "typed/native/"
	typedapi  = vxcLint + "typedapi"
	shared    = vxcLint + "host/internal/shared"
)

type linterEntry struct {
	Name    string `json:"name"`
	Module  string `json:"module"`
	Version string `json:"version"`
	License string `json:"license"`
	Status  string `json:"status"`
}

type upstream struct {
	importPath string
	dir        string
	moduleDir  string
	goVersion  string
	pkg        string
	license    string
	names      map[string]bool
	others     []string
}

var goLine = regexp.MustCompile(`(?m)^go (\d+\.\d+)`)

func readEntry(root, name string) (linterEntry, error) {
	raw, err := os.ReadFile(filepath.Join(root, "lint", "coverage", "golangci.json"))
	if err != nil {
		return linterEntry{}, err
	}
	var inv struct {
		Linters []linterEntry `json:"linters"`
	}
	if err := json.Unmarshal(raw, &inv); err != nil {
		return linterEntry{}, err
	}
	for _, l := range inv.Linters {
		if l.Name == name {
			return l, nil
		}
	}
	return linterEntry{}, fmt.Errorf("lint/coverage/golangci.json has no linter %q", name)
}

func (p *port) resolve() error {
	entry, err := readEntry(p.root, p.name)
	if err != nil {
		return err
	}
	if entry.Status != "hosted" {
		return fmt.Errorf("%s is %q in lint/coverage/golangci.json, not hosted", p.name, entry.Status)
	}
	p.entry = entry
	p.target = p.native(p.name)
	if _, err := os.Stat(p.target); err == nil {
		return fmt.Errorf("%s exists: the linter is ported or half ported", p.target)
	}
	pkg, err := loadHost(p.lint("host"))
	if err != nil {
		return err
	}
	h, err := pkg.linter(p.name)
	if err != nil {
		return err
	}
	p.host = h
	for _, t := range h.unsupported {
		p.left("%s", t)
	}
	up := upstream{importPath: h.upstream, dir: p.upstreamDir, moduleDir: p.moduleDir, goVersion: p.goVersion}
	if up.dir == "" {
		if up.dir, err = goOutput(p.lint(), "list", "-f", "{{.Dir}}", h.upstream); err != nil {
			return err
		}
	}
	if up.moduleDir == "" {
		if up.moduleDir, err = goOutput(p.lint(), "list", "-f", "{{.Module.Dir}}", h.upstream); err != nil {
			return err
		}
	}
	if up.goVersion == "" {
		mod, err := os.ReadFile(filepath.Join(up.moduleDir, "go.mod"))
		if err != nil {
			return fmt.Errorf("no go.mod of the upstream module to read the Go version from, pass -go: %w", err)
		}
		m := goLine.FindSubmatch(mod)
		if m == nil {
			return errors.New("the upstream go.mod has no go line: pass -go")
		}
		up.goVersion = string(m[1])
	}
	p.upstream = up
	p.note("upstream %s at %s, hosted through %s", h.upstream, strings.TrimPrefix(up.dir, p.root+string(filepath.Separator)), h.kind)
	return nil
}
