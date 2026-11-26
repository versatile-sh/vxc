// Package coverage holds the inventory of golangci-lint's linters and formatters with what vxlint runs for each, and
// renders it as docs/linters-coverage.md.
package coverage

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Status says how vxlint covers a linter: native, hosted, partial, vxfmt or missing.
type Status string

// The statuses, from complete to absent.
const (
	Native  Status = "native"
	Hosted  Status = "hosted"
	Partial Status = "partial"
	Vxfmt   Status = "vxfmt"
	Missing Status = "missing"
)

// Linter is one golangci-lint 2.15.0 linter or formatter: its upstream, what it loads, how often real configs enable it
// and what vxlint runs for it.
type Linter struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Module     string `json:"module"`
	Version    string `json:"version"`
	License    string `json:"license"`
	Wrap       string `json:"wrap"`
	Load       string `json:"load"`
	Types      bool   `json:"types"`
	Facts      bool   `json:"facts"`
	SSA        bool   `json:"ssa"`
	Default    bool   `json:"default"`
	Fast       bool   `json:"fast"`
	Deprecated bool   `json:"deprecated"`
	Uses       int    `json:"uses"`
	Status     Status `json:"status"`
	Vxlint     string `json:"vxlint"`
	Note       string `json:"note"`
}

// Inventory is the data the table is rendered from, with the sweep it counts uses in.
type Inventory struct {
	Peer    string   `json:"peer"`
	Sweep   string   `json:"sweep"`
	Configs int      `json:"configs"`
	Linters []Linter `json:"linters"`
}

//go:embed golangci.json
var raw []byte

// Load returns the inventory, linters ordered by uses, then by name.
func Load() (Inventory, error) {
	var inv Inventory
	if err := json.Unmarshal(raw, &inv); err != nil {
		return inv, fmt.Errorf("coverage: %w", err)
	}
	slices.SortStableFunc(inv.Linters, func(a, b Linter) int {
		if a.Uses != b.Uses {
			return b.Uses - a.Uses
		}
		return strings.Compare(a.Name, b.Name)
	})
	return inv, nil
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return ""
}

// Render writes the Markdown page: totals by status and kind, then one row per linter.
func Render(inv Inventory) string {
	var b strings.Builder
	b.WriteString("# Linter coverage\n\n<!-- Generated from lint/coverage/golangci.json by `go test ./lint/coverage -update`. Do not edit. -->\n\n")
	fmt.Fprintf(&b, "Every linter and formatter of %s and what `vxlint` runs for it. `Uses` counts the configs that enable it among %d `.golangci.*` files of %s.\n\n", inv.Peer, inv.Configs, inv.Sweep)
	b.WriteString("| Status | Meaning |\n|---|---|\n")
	b.WriteString("| native | A vxlint rule reimplements it; findings equal by conformance |\n")
	b.WriteString("| hosted | Its upstream `go/analysis` code runs unmodified in vxlint's typed engine |\n")
	b.WriteString("| partial | Some of its checks or options are covered, natively or hosted; the note says which |\n")
	b.WriteString("| vxfmt | A formatter `vxfmt` reproduces byte for byte |\n")
	b.WriteString("| missing | Not covered yet |\n\n")
	b.WriteString("## Totals\n\n| | " + strings.Join(statusNames(), " | ") + " | all |\n|---|" + strings.Repeat("---|", len(statusNames())+1) + "\n")
	for _, k := range []string{"linter", "formatter"} {
		for _, typed := range []bool{false, true} {
			if k == "formatter" && typed {
				continue
			}
			label := k + "s"
			if k == "linter" {
				label = map[bool]string{false: "syntax linters", true: "typed linters"}[typed]
			}
			total := 0
			cells := make([]string, 0, len(statusNames()))
			for _, s := range statusNames() {
				n := 0
				for _, l := range inv.Linters {
					if l.Kind == k && l.Types == typed && string(l.Status) == s {
						n++
					}
				}
				total += n
				cells = append(cells, fmt.Sprint(n))
			}
			fmt.Fprintf(&b, "| %s | %s | %d |\n", label, strings.Join(cells, " | "), total)
		}
	}
	b.WriteString("\n## Table\n\n`Wrap`: how golangci-lint runs it: `A` hands the upstream `*analysis.Analyzer` over as is, `C` wraps a library or analyzers in golangci-lint's own glue (settings, messages, filters; GPL-3.0), `T` is golangci-lint's own in-tree code (GPL-3.0), `F` a formatter. `Load`: what golangci-lint loads for it (`Syntax` or `TypesInfo`). `Facts` and `SSA`: its analyzer exports facts across packages or builds SSA. `Default`: in golangci-lint's `standard` set. `Licence` is the upstream analyzer's, not golangci-lint's: golangci-lint's own glue (`C`, `T`) is GPL-3.0 whatever the upstream's licence, so vxlint hosts the upstream code and writes its own glue from the documented behaviour; a GPL upstream is reimplemented or delegated, never hosted. The totals count the deprecated aliases.\n\n")
	b.WriteString("| Linter | Uses | Status | vxlint | Upstream | Version | Licence | Wrap | Load | Facts | SSA | Default | Note |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, l := range inv.Linters {
		name := l.Name
		if l.Kind == "formatter" {
			name += " (formatter)"
		}
		if l.Deprecated {
			name += " (deprecated)"
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n", name, l.Uses, l.Status, code(l.Vxlint), code(l.Module), l.Version, l.License, l.Wrap, l.Load, yes(l.Facts), yes(l.SSA), yes(l.Default), l.Note)
	}
	return b.String()
}

func code(s string) string {
	if s == "" {
		return ""
	}
	return "`" + s + "`"
}

func statusNames() []string {
	return []string{string(Native), string(Hosted), string(Partial), string(Vxfmt), string(Missing)}
}
