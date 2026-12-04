// Command port-linter writes the mechanical part of a port of a hosted linter into lint/typed/native/<name>: the upstream
// package without comments, its registration and settings, oracle fixtures, recordings and the generated files.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type variant struct {
	name     string
	settings string
	packages []string
}

type options struct {
	root        string
	name        string
	issue       int
	upstreamDir string
	moduleDir   string
	goVersion   string
	variants    []variant
	skip        []string
	generate    bool
	reports     bool
	elsewhere   bool
}

type port struct {
	options
	out      io.Writer
	entry    linterEntry
	host     hostLinter
	upstream upstream
	target   string
	todo     []string
	notes    []string
}

type step struct {
	name string
	run  func(*port) error
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errw io.Writer) int {
	o, err := parse(args, errw)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(errw, "port-linter:", err)
		}
		return 2
	}
	p := &port{options: o, out: out}
	if err := p.all(); err != nil {
		fmt.Fprintln(errw, "port-linter:", err)
		p.summary()
		return 1
	}
	p.summary()
	if len(p.todo) > 0 {
		return 3
	}
	return 0
}

func parse(args []string, errw io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("port-linter", flag.ContinueOnError)
	fs.SetOutput(errw)
	fs.StringVar(&o.root, "root", "", "repository root (default: the directory holding go.work, from the working directory up)")
	fs.IntVar(&o.issue, "issue", 313, "issue number the change fragment is named after")
	fs.StringVar(&o.upstreamDir, "upstream", "", "directory of the upstream analyzer package (default: go list in lint)")
	fs.StringVar(&o.moduleDir, "module-dir", "", "directory of the upstream module, for its licence and go.mod (default: go list -m in lint)")
	fs.StringVar(&o.goVersion, "go", "", "Go version of the oracle fixtures, as 1.24 (default: the go line of the upstream go.mod)")
	fs.BoolVar(&o.generate, "generate-only", false, "write the files and run no go command: no build, no recording, no generated files")
	fs.BoolVar(&o.reports, "reports", true, "regenerate docs/benchmarks after the recordings")
	fs.BoolVar(&o.elsewhere, "tmpdir-check", true, "run the oracle a second time under a TMPDIR of another length")
	fs.Func("variant", "settings variant of the oracle as name=pkg,pkg={json}: the upstream test packages that need those linters.settings", func(v string) error {
		parts := strings.SplitN(v, "=", 3)
		if len(parts) != 3 || parts[0] == "" || parts[1] == "" || !strings.HasPrefix(parts[2], "{") {
			return fmt.Errorf("want name=pkg,pkg={json}, got %q", v)
		}
		o.variants = append(o.variants, variant{name: parts[0], packages: strings.Split(parts[1], ","), settings: parts[2]})
		return nil
	})
	fs.Func("skip", "upstream test package the hosted settings cannot express, left out of the fixtures (repeatable)", func(v string) error {
		o.skip = append(o.skip, v)
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() != 1 {
		return o, errors.New("usage: port-linter [flags] <linter name>")
	}
	o.name = fs.Arg(0)
	if o.root == "" {
		root, err := findRoot()
		if err != nil {
			return o, err
		}
		o.root = root
	}
	return o, nil
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.work above the working directory: pass -root")
		}
		dir = parent
	}
}

func (p *port) steps() []step {
	steps := []step{
		{"resolve", (*port).resolve},
		{"vendor", (*port).vendor},
		{"settings", (*port).settings},
		{"register", (*port).register},
		{"fixtures", (*port).fixtures},
		{"inventory", (*port).inventory},
	}
	if p.generate {
		return steps
	}
	return append(steps,
		step{"format", (*port).format},
		step{"build", (*port).build},
		step{"record", (*port).record},
		step{"generated", (*port).generated},
		step{"gates", (*port).gates},
	)
}

func (p *port) all() error {
	start := time.Now()
	sums := filepath.Join(p.root, "go.work.sum")
	if before, err := os.ReadFile(sums); err == nil {
		defer func() {
			if after, err := os.ReadFile(sums); err == nil && string(after) != string(before) && os.WriteFile(sums, before, 0o644) == nil {
				p.note("go.work.sum restored: the go commands of this run rewrote it")
			}
		}()
	}
	for _, s := range p.steps() {
		t := time.Now()
		err := s.run(p)
		fmt.Fprintf(p.out, "step %-9s %6.1fs\n", s.name, time.Since(t).Seconds())
		if err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
	}
	fmt.Fprintf(p.out, "total          %6.1fs\n", time.Since(start).Seconds())
	return nil
}

func (p *port) lint(elem ...string) string {
	return filepath.Join(append([]string{p.root, "lint"}, elem...)...)
}

func (p *port) native(elem ...string) string {
	return p.lint(append([]string{"typed", "native"}, elem...)...)
}

func (p *port) left(format string, args ...any) {
	if t := fmt.Sprintf(format, args...); !slices.Contains(p.todo, t) {
		p.todo = append(p.todo, t)
	}
}

func (p *port) note(format string, args ...any) {
	if n := fmt.Sprintf(format, args...); !slices.Contains(p.notes, n) {
		p.notes = append(p.notes, n)
	}
}

func (p *port) summary() {
	for _, n := range p.notes {
		fmt.Fprintln(p.out, "note:", n)
	}
	for _, t := range p.todo {
		fmt.Fprintln(p.out, "left for a person:", t)
	}
	fmt.Fprintf(p.out, "%s: %d left for a person\n", p.name, len(p.todo))
}
