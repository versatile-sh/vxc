package app

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type extraFlags struct {
	on       bool
	profiles []string
	fuzz     string
	bench    bool
	keep     bool
	outdir   string
}

func extraArg(name string, profile bool, valid func(string) bool) flagRule {
	return flagRule{value: true, apply: func(g *goFlags, v string) bool {
		g.test = append(g.test, "-test."+name+"="+v)
		g.extra.on = true
		if profile {
			g.extra.profiles = append(g.extra.profiles, name)
			g.extra.keep = g.extra.keep || name != "trace"
		}
		return v != "" && (valid == nil || valid(v))
	}}
}

func isRate(v string) bool {
	n, err := strconv.Atoi(v)
	return err == nil && n >= 0
}

func isBenchtime(v string) bool {
	if n, ok := strings.CutSuffix(v, "x"); ok {
		c, err := strconv.Atoi(n)
		return err == nil && c > 0
	}
	d, err := time.ParseDuration(v)
	return err == nil && d > 0
}

func (g *goFlags) settleExtra() {
	if g.extra.on {
		g.fresh = true
	}
	if g.cover.outdir != "" && !g.cover.on && len(g.extra.profiles) == 0 {
		g.cacheable = false
	}
}

func outputDir(dir string, rf goFlags) string {
	if rf.cover.outdir == "" {
		return dir
	}
	if filepath.IsAbs(rf.cover.outdir) {
		return rf.cover.outdir
	}
	return filepath.Join(dir, rf.cover.outdir)
}

func keepTestBinary(bin, outdir, importPath string) error {
	src, err := os.Open(bin)
	if err != nil {
		return err
	}
	defer src.Close()
	root, err := os.OpenRoot(outdir)
	if err != nil {
		return err
	}
	defer root.Close()
	dst, err := root.OpenFile(path.Base(importPath)+".test", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return fmt.Errorf("keeping the test binary: %w", err)
	}
	return dst.Close()
}

func (g goFlags) streams() bool {
	return g.extra.fuzz != "" || g.extra.bench
}
