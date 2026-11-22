package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	fmtconfig "github.com/versatile-sh/vxc/fmt/config"
	fmtmigrate "github.com/versatile-sh/vxc/fmt/migrate"
	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/lint/golang"
	lintmigrate "github.com/versatile-sh/vxc/lint/migrate"
	"github.com/versatile-sh/vxc/lint/rules"
)

type part struct {
	tool, from, body string
}

func migrateSuite(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vxc migrate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	write := fs.Bool("write", false, "write vxc.yml into the directory (default: print it)")
	force := fs.Bool("force", false, "with -write, replace the sections an existing vxc.yml already has")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: vxc migrate [flags] [dir]\n\nWrites one vxc.yml from the .vxlint.yml and .vxfmt.yml of dir, or, for a tool without one, from its .golangci.yml.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	parts, err := gather(dir)
	if err != nil {
		fmt.Fprintln(stderr, "vxc migrate:", err)
		return 2
	}
	if len(parts) == 0 {
		fmt.Fprintf(stderr, "vxc migrate: nothing to migrate in %s: no .vxlint.yml, .vxfmt.yml or .golangci.yml\n", dir)
		return 1
	}
	target := filepath.Join(dir, config.SuiteNames[0])
	if found, _ := config.Nearest(dir, dir, config.SuiteNames); found != "" {
		target = found
	}
	data, err := os.ReadFile(filepath.Clean(target))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "vxc migrate:", err)
		return 2
	}
	for _, p := range parts {
		if data, err = config.WithSection(target, data, p.tool, p.body, *force); err != nil {
			fmt.Fprintln(stderr, "vxc migrate:", err)
			return 2
		}
		fmt.Fprintf(stderr, "%s: from %s\n", p.tool, p.from)
	}
	if !*write {
		_, _ = stdout.Write(data)
		return 0
	}
	if err := config.WriteFile(target, data); err != nil {
		fmt.Fprintln(stderr, "vxc migrate:", err)
		return 2
	}
	fmt.Fprintf(stderr, "wrote %s; the per-tool files it replaces can be deleted\n", target)
	return 0
}

type migrator struct {
	tool     string
	names    []string
	golangci func(dir string) ([]part, error)
}

var migrators = []migrator{
	{tool: "lint", names: rules.FileNames, golangci: lintFromGolangci},
	{tool: "fmt", names: fmtconfig.FileNames, golangci: fmtFromGolangci},
}

func gather(dir string) ([]part, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	var parts []part
	for _, m := range migrators {
		p, err := perTool(abs, m.tool, m.names)
		if err == nil && len(p) == 0 {
			p, err = m.golangci(abs)
		}
		if err != nil {
			return nil, err
		}
		parts = append(parts, p...)
	}
	return parts, nil
}

func perTool(dir, tool string, names []string) ([]part, error) {
	path, err := config.Nearest(dir, dir, names)
	if err != nil || path == "" {
		return nil, err
	}
	body, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	return []part{{tool: tool, from: path, body: string(body)}}, nil
}

func lintFromGolangci(dir string) ([]part, error) {
	modRoot := dir
	if root, _, err := golang.Locate(dir); err == nil {
		modRoot = root
	}
	res, err := lintmigrate.Migrate(dir, modRoot)
	if err != nil || res.Config == "" {
		return nil, err
	}
	if real, _ := filepath.EvalSymlinks(dir); filepath.Dir(res.Path()) != real {
		return nil, fmt.Errorf("the lint config belongs in %s; run vxc migrate there", filepath.Dir(res.Path()))
	}
	return []part{{tool: "lint", from: filepath.Join(dir, res.Sources[0].Path), body: res.Config}}, nil
}

func fmtFromGolangci(dir string) ([]part, error) {
	src := fmtmigrate.Find(dir)
	if src == "" {
		return nil, nil
	}
	res, err := fmtmigrate.Migrate(src)
	if err != nil || res.Config == "" {
		return nil, err
	}
	return []part{{tool: "fmt", from: src, body: res.Config}}, nil
}
