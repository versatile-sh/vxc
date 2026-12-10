package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	fmtconfig "github.com/versatile-sh/vxc/fmt/config"
	fmtmigrate "github.com/versatile-sh/vxc/fmt/migrate"
	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/kit/golangcisettings"
	"github.com/versatile-sh/vxc/lint/golang"
	lintmigrate "github.com/versatile-sh/vxc/lint/migrate"
	"github.com/versatile-sh/vxc/lint/rules"
)

type part struct {
	tool, from, body string
	also             []string
	lint             *lintmigrate.Result
	fmt              *fmtmigrate.Result
}

func migrateSuite(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vxc migrate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	write := fs.Bool("write", false, "write vxc.yml into the directory (default: print it)")
	force := fs.Bool("force", false, "with -write, replace the sections an existing vxc.yml already has")
	verbose := fs.Bool("v", false, "print the report per linter and setting, and the lines of vxc.yml each tool takes")
	strict := fs.Bool("strict", false, "exit 3 and write nothing when vxc.yml would not carry every linter, formatter and setting of the .golangci.yml")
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
	if ge, ok := errors.AsType[*golangcisettings.Error](err); ok {
		fmt.Fprint(stderr, ge.Terminated())
		return 3
	}
	if le, ok := errors.AsType[*fmtmigrate.LoadError](err); ok {
		if !le.Migrate {
			fmt.Fprintf(stderr, "Error: %s\n", le.Text)
		}
		fmt.Fprintf(stderr, "The command is terminated due to an error: %s\n", le.Text)
		return 3
	}
	if err != nil {
		fmt.Fprintln(stderr, "vxc migrate:", err)
		return 2
	}
	cov := coverageOf(parts)
	if *verbose {
		cov.report(stderr, parts)
	}
	if *strict && len(cov.lost) > 0 {
		fmt.Fprintf(stderr, "vxc migrate: -strict: vxc.yml would not carry %s; nothing written\n", strings.Join(cov.lost, ", "))
		return 3
	}
	if !slices.ContainsFunc(parts, func(p part) bool { return p.body != "" }) {
		fmt.Fprintf(stderr, "vxc migrate: nothing to migrate in %s: no .vxlint.yml, .vxfmt.yml or .golangci.yml with a setting vxc runs\n", dir)
		cov.verdict(stderr, parts, "", func(p string) string { return p })
		return 1
	}
	target, err := config.SuitePath(dir)
	if err != nil {
		fmt.Fprintln(stderr, "vxc migrate:", err)
		return 2
	}
	data, err := os.ReadFile(filepath.Clean(target))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "vxc migrate:", err)
		return 2
	}
	for _, p := range parts {
		if p.body == "" {
			continue
		}
		if data, err = config.WithSection(target, data, p.tool, p.body, *force); err != nil {
			fmt.Fprintln(stderr, "vxc migrate:", err)
			return 2
		}
		if *verbose {
			fmt.Fprintf(stderr, "%s: from %s\n", p.tool, p.from)
		}
	}
	piped := !isTerminal(stdout)
	rel := func(p string) string { return p }
	if !*verbose {
		if wd, err := os.Getwd(); err == nil {
			rel = relTo(wd)
		}
		arg := ""
		if filepath.Clean(dir) != "." {
			arg = dir
		}
		cov.summary(ctx, stderr, rel, arg, parts, *write, piped)
		fmt.Fprintln(stderr)
	}
	if ctx.Err() != nil {
		return 130
	}
	trailer := func() {
		if !*verbose && slices.ContainsFunc(parts, func(p part) bool { return p.lint != nil || p.fmt != nil }) {
			fmt.Fprintln(stderr, "Per linter and setting: vxc migrate -v")
		}
	}
	if !*write {
		if piped || *verbose {
			_, _ = stdout.Write(data)
		}
		cov.verdict(stderr, parts, "", rel)
		trailer()
		return 0
	}
	if err := config.WriteFile(target, data); err != nil {
		fmt.Fprintln(stderr, "vxc migrate:", err)
		return 2
	}
	cov.verdict(stderr, parts, target, rel)
	trailer()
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
	if err != nil || len(res.Sources) == 0 {
		return nil, err
	}
	if resolved, _ := filepath.EvalSymlinks(dir); res.Config != "" && filepath.Dir(res.Path()) != resolved {
		return nil, fmt.Errorf("the lint config belongs in %s; run vxc migrate there", filepath.Dir(res.Path()))
	}
	var also []string
	for _, src := range res.Sources[1:] {
		also = append(also, filepath.Join(dir, src.Path))
	}
	return []part{{tool: "lint", from: filepath.Join(dir, res.Sources[0].Path), also: also, body: res.Config, lint: res}}, nil
}

func fmtFromGolangci(dir string) ([]part, error) {
	src := fmtmigrate.Find(dir)
	if src == "" {
		return nil, nil
	}
	res, err := fmtmigrate.MigrateFmt(src)
	if err != nil || res.Config == "" && len(res.Lost()) == 0 {
		return nil, err
	}
	return []part{{tool: "fmt", from: src, body: res.Config, fmt: res}}, nil
}
