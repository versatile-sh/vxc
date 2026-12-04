package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/versatile-sh/vxc/kit/diff"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
)

type newCodeFlags struct {
	onlyNew    bool
	rev        string
	patch      string
	mergeBase  string
	wholeFiles bool
}

func (n *newCodeFlags) register(fs *flag.FlagSet) {
	fs.BoolVar(&n.onlyNew, "new", false, "report only findings on lines of the unstaged and untracked changes, or else of the last commit")
	fs.StringVar(&n.rev, "new-from-rev", "", "report only findings on lines changed since git revision `rev`, untracked files included")
	fs.StringVar(&n.patch, "new-from-patch", "", "report only findings on lines the unified patch at `path` adds")
	fs.StringVar(&n.mergeBase, "new-from-merge-base", "", "report only findings on lines changed since the merge base of `rev` and HEAD")
	fs.BoolVar(&n.wholeFiles, "whole-files", false, "with a -new flag, report findings anywhere in a changed file")
}

func (n *newCodeFlags) fromConfig(cfg *rules.Config) {
	if cfg == nil || n.active() {
		return
	}
	c := cfg.NewCode
	n.onlyNew, n.rev, n.mergeBase, n.patch = c.New, c.FromRev, c.FromMergeBase, c.FromPatch
	n.wholeFiles = n.wholeFiles || c.WholeFiles
}

func (n *newCodeFlags) active() bool {
	return n.onlyNew || n.rev != "" || n.patch != "" || n.mergeBase != ""
}

type newCode struct {
	changes diff.Changes
	cwd     string
}

func (n *newCodeFlags) load(ctx context.Context) (newCode, error) {
	if !n.active() {
		return newCode{}, nil
	}
	set := 0
	for _, on := range []bool{n.onlyNew, n.rev != "", n.patch != "", n.mergeBase != ""} {
		if on {
			set++
		}
	}
	if set > 1 {
		return newCode{}, errors.New("use only one of -new, -new-from-rev, -new-from-patch and -new-from-merge-base")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return newCode{}, err
	}
	var changes diff.Changes
	if n.patch != "" {
		changes, err = parsePatch(n.patch)
	} else {
		changes, err = diff.Git(ctx, cwd, diff.Request{Rev: n.rev, MergeBase: n.mergeBase})
	}
	if err != nil {
		return newCode{}, err
	}
	if n.wholeFiles {
		changes = changes.Whole()
	}
	return newCode{changes, cwd}, nil
}

func parsePatch(path string) (diff.Changes, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return diff.Parse(f)
}

func (c newCode) rel(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if rel, err := filepath.Rel(c.cwd, abs); err == nil {
		return filepath.ToSlash(rel)
	}
	return path
}

func (c newCode) on() bool {
	return c.changes != nil
}

func (c newCode) keeper() func(path string) bool {
	if !c.on() {
		return func(string) bool { return true }
	}
	dirs := c.changes.Dirs()
	return func(path string) bool { return dirs[filepath.ToSlash(filepath.Dir(c.rel(path)))] }
}

func (c newCode) findings(fs []port.Finding) []port.Finding {
	if !c.on() {
		return fs
	}
	kept := fs[:0:0]
	for _, f := range fs {
		if c.changes.Has(c.rel(f.Pos.Filename), f.Pos.Line) {
			kept = append(kept, f)
		}
	}
	return kept
}

func (n *newCodeFlags) scope(cfg *rules.Config, errOut io.Writer) (newCode, error) {
	fromConfig := !n.active()
	n.fromConfig(cfg)
	fromConfig = fromConfig && n.active()
	scope, err := n.load(context.Background())
	if err != nil && fromConfig {
		fmt.Fprintf(errOut, "level=warning msg=\"Can't process result by diff processor: %v\"\n", err)
		return newCode{}, nil
	}
	return scope, err
}
