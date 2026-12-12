// Command vxtestconform runs the vxtest conformance scenarios against go test, the same matrix as `vxbench conform -tools vxtest`, in a binary that builds on every OS.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/versatile-sh/vxc/bench/conformance"
)

const toolName = "vxtest"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		stop()
		os.Exit(2)
	}
}

func run(ctx context.Context, args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("vxtestconform", flag.ContinueOnError)
	fs.SetOutput(errOut)
	root := fs.String("root", ".", "repository root")
	tags := fs.String("tags", "", "comma-separated tags: run only the scenarios carrying one of them")
	exclude := fs.String("exclude-tags", "", "comma-separated tags: leave out the scenarios carrying one of them")
	minEqual := fs.Int("min", 0, "fail when fewer scenarios are equal")
	bin := fs.String("vxtest", "", "vxtest binary (default: built from <root>/test/cmd/vxtest)")
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "scenarios run in parallel")
	if err := fs.Parse(args); err != nil {
		return err
	}
	abs, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	scenarios, err := conformance.Load(filepath.Join(abs, "bench", "conformance", "scenarios"))
	if err != nil {
		return err
	}
	bins := map[string]string{toolName: *bin}
	if bins[toolName] == "" {
		dir, err := os.MkdirTemp("", "vxtestconform-")
		if err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(dir) }()
		bins[toolName] = filepath.Join(dir, "vxtest"+exeSuffix())
		build := exec.CommandContext(ctx, "go", "install", "./test/cmd/vxtest")
		build.Dir, build.Stderr = abs, errOut
		build.Env = append(os.Environ(), "GOBIN="+dir)
		if err := build.Run(); err != nil {
			return fmt.Errorf("build vxtest: %w", err)
		}
	}
	tools := conformance.Tools(abs, bins, os.Environ())
	if err := conformance.Validate(scenarios, tools); err != nil {
		return err
	}
	var tool conformance.Tool
	for _, t := range tools {
		if t.Name == toolName {
			tool = t
		}
	}
	versions := map[string]string{}
	var peerNames []string
	for _, p := range tool.Peers {
		peerNames = append(peerNames, p.Name)
		v, err := p.Version(ctx)
		if err != nil {
			return fmt.Errorf("peer %s: %w", p.Name, err)
		}
		versions[p.Name] = v
	}
	opts := conformance.Options{Tags: split(*tags), ExcludeTags: split(*exclude), Workers: *workers}
	cells, err := conformance.Run(ctx, tool, scenarios, versions, opts)
	if err != nil {
		return err
	}
	rep := &conformance.Report{
		Cells:  map[string][]conformance.Cell{toolName: cells},
		Matrix: conformance.Summarise(toolName, peerNames, versions, cells),
	}
	if err := rep.WriteMarkdown(out); err != nil {
		return err
	}
	for _, c := range cells {
		if c.Status == conformance.Fail {
			fmt.Fprintf(errOut, "%s\n  vxtest: %s\n  go test: %s\n", c.Scenario, c.Self.Reason, c.Theirs.Reason)
		}
	}
	if problems := rep.Problems(true, *minEqual); len(problems) > 0 {
		return errors.New("conformance: " + strings.Join(problems, "; "))
	}
	return nil
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func split(s string) []string {
	var out []string
	for p := range strings.SplitSeq(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
