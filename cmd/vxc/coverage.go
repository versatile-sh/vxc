package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	lintmigrate "github.com/versatile-sh/vxc/lint/migrate"
)

type coverage struct {
	moved, lost []string
	fmtSide     bool
}

func (c coverage) onFmtSide(linter string) bool {
	return slices.Contains(c.moved, linter) || c.fmtSide && strings.HasPrefix(linter, "formatters.")
}

func coverageOf(parts []part) coverage {
	var c coverage
	for _, p := range parts {
		if p.fmt != nil {
			c.fmtSide = true
			c.moved = append(c.moved, p.fmt.Migrated()...)
		}
	}
	for _, p := range parts {
		var lost []string
		switch {
		case p.lint != nil:
			lost = slices.DeleteFunc(p.lint.Lost(), func(n string) bool { return c.onFmtSide(strings.TrimSuffix(n, " (partial)")) })
		case p.fmt != nil:
			lost = p.fmt.Lost()
		}
		for _, n := range lost {
			if !slices.Contains(c.lost, n) {
				c.lost = append(c.lost, n)
			}
		}
	}
	return c
}

func (c coverage) report(w io.Writer, parts []part) {
	for _, p := range parts {
		switch {
		case p.lint != nil:
			fmt.Fprintf(w, "lint: report for %s\n", p.from)
			items := slices.DeleteFunc(slices.Clone(p.lint.Items), func(it lintmigrate.Item) bool {
				return it.Status != lintmigrate.Migrated && c.onFmtSide(it.Linter)
			})
			lintmigrate.Report(w, p.lint.Sources, items)
		case p.fmt != nil:
			fmt.Fprintf(w, "fmt: report for %s\n", p.from)
			p.fmt.Report(w)
		}
	}
	if len(c.moved) > 0 {
		fmt.Fprintf(w, "Formatters in the fmt: section: %s. vxc lint does not report unformatted files from vxc.yml: run `vxc fmt -check` in CI to check them.\n", strings.Join(c.moved, ", "))
	}
}

func (c coverage) verdict(w io.Writer, parts []part, target string, rel func(string) string) {
	var replaced, kept []string
	for _, p := range parts {
		golangci := p.lint != nil || p.fmt != nil
		for _, from := range append([]string{p.from}, p.also...) {
			switch {
			case golangci && len(c.lost) > 0:
				if !slices.Contains(kept, from) {
					kept = append(kept, from)
				}
			case !slices.Contains(replaced, from):
				replaced = append(replaced, from)
			}
		}
	}
	replaced = slices.DeleteFunc(replaced, func(f string) bool { return slices.Contains(kept, f) })
	for i := range replaced {
		replaced[i] = rel(replaced[i])
	}
	for i := range kept {
		kept[i] = rel(kept[i])
	}
	if target != "" {
		fmt.Fprintf(w, "wrote %s\n", rel(target))
	}
	if len(replaced) > 0 {
		fmt.Fprintf(w, "%s can be deleted: vxc.yml replaces it\n", strings.Join(replaced, ", "))
	}
	if len(kept) > 0 {
		fmt.Fprintf(w, "keep %s and run golangci-lint for what vxc.yml does not carry: %s (vxc migrate -strict fails on this)\n", strings.Join(kept, ", "), strings.Join(c.lost, ", "))
	}
}
