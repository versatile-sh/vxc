package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/bench/conformance"
	"github.com/versatile-sh/vxc/kit/peers"
)

func conformCmd(ctx context.Context, args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("vxbench conform", flag.ContinueOnError)
	fs.SetOutput(errOut)
	root := fs.String("root", ".", "repository root: the DIVERGENCES.md files and the vxlint build are relative to it")
	dir := fs.String("scenarios", "", "scenario directory (default: <root>/bench/conformance/scenarios)")
	only := fs.String("tools", "", "comma-separated tools to run (default: all)")
	tags := fs.String("tags", "", "comma-separated tags: run only the scenarios carrying one of them")
	exclude := fs.String("exclude-tags", "", "comma-separated tags: leave out the scenarios carrying one of them")
	outDir := fs.String("out", "", "directory for conformance.json and conformance.md")
	minEqual := fs.Int("min", 0, "fail when a tool and peer has fewer equal scenarios")
	requirePeers := fs.Bool("require-peers", false, "fail when a peer is not installed instead of skipping it")
	vxlint := fs.String("vxlint", "", "vxlint binary (default: built from <root>/lint/cmd/vxlint)")
	vxfmt := fs.String("vxfmt", "", "vxfmt binary (default: built from <root>/fmt/cmd/vxfmt)")
	vxtest := fs.String("vxtest", "", "vxtest binary (default: built from <root>/test/cmd/vxtest)")
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "scenarios run in parallel")
	if err := fs.Parse(args); err != nil {
		return err
	}
	abs, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	if *dir == "" {
		*dir = filepath.Join(abs, "bench", "conformance", "scenarios")
	}
	scenarios, err := conformance.Load(*dir)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "vxc-conform-bin-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	bins := map[string]string{"vxlint": *vxlint, "vxfmt": *vxfmt, "vxtest": *vxtest}
	for name, pkg := range map[string]string{"vxlint": "./lint/cmd/vxlint", "vxfmt": "./fmt/cmd/vxfmt", "vxtest": "./test/cmd/vxtest"} {
		if bins[name] != "" {
			continue
		}
		bins[name] = filepath.Join(tmp, name)
		build := exec.CommandContext(ctx, "go", "build", "-o", bins[name], pkg)
		build.Dir, build.Stderr = abs, errOut
		if err := build.Run(); err != nil {
			return fmt.Errorf("build %s: %w", name, err)
		}
	}
	tools := conformance.Tools(abs, bins, os.Environ())
	if err := conformance.Validate(scenarios, tools); err != nil {
		return err
	}
	pinned, err := peers.Load()
	if err != nil {
		return err
	}
	peerPins := pinned.Stamp()
	rep := &conformance.Report{Cells: map[string][]conformance.Cell{}, Pending: conformance.Pending, NotPeers: conformance.NotPeers, Pins: peerPins}
	opts := conformance.Options{Tags: splitComma(*tags), ExcludeTags: splitComma(*exclude), Workers: *workers}
	for _, tool := range tools {
		if *only != "" && !slices.Contains(splitComma(*only), tool.Name) {
			continue
		}
		versions := map[string]string{}
		var peerNames []string
		for _, p := range tool.Peers {
			peerNames = append(peerNames, p.Name)
			if v, err := p.Version(ctx); err == nil {
				versions[p.Name] = v
			} else {
				fmt.Fprintf(errOut, "%s: peer %s skipped: %v\n", tool.Name, p.Name, err)
			}
		}
		cells, err := conformance.Run(ctx, tool, scenarios, versions, opts)
		if err != nil {
			return err
		}
		rep.Cells[tool.Name] = cells
		rep.Matrix = append(rep.Matrix, conformance.Summarise(tool.Name, peerNames, versions, cells)...)
	}
	if *outDir != "" {
		if err := writeReport(*outDir, rep); err != nil {
			return err
		}
	}
	if err := rep.WriteMarkdown(out); err != nil {
		return err
	}
	if problems := rep.Problems(*requirePeers, *minEqual); len(problems) > 0 {
		return errors.New("conformance: " + strings.Join(problems, "; "))
	}
	return nil
}

func writeReport(dir string, rep *conformance.Report) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	for name, write := range map[string]func(io.Writer) error{"conformance.json": rep.WriteJSON, "conformance.md": rep.WriteMarkdown} {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if err := errors.Join(write(f), f.Close()); err != nil {
			return err
		}
	}
	return nil
}

func splitComma(s string) []string {
	var out []string
	for p := range strings.SplitSeq(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
