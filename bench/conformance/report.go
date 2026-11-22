package conformance

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// Tools are the suites: vxlint against golangci-lint and vlint, kit/load against go list. root is the repository root,
// env the environment the sides start from.
func Tools(root, vxlintBin string, env []string) []Tool {
	return []Tool{
		{Name: "vxlint", Self: Vxlint(env, vxlintBin), Peers: []Side{GolangciLint(env), Vlint(env)}, Divergences: filepath.Join(root, "lint", "DIVERGENCES.md"),
			Rewrites: map[string]func(string) string{"nolint-unused-text": NolintText}},
		{Name: "kit/load", Self: KitLoad(env), Peers: []Side{GoList(env)}, Divergences: filepath.Join(root, "kit", "load", "DIVERGENCES.md")},
	}
}

// Pending names the tools that have no suite yet because their module is not on main, with the peers they will have.
var Pending = map[string][]string{
	"vxfmt":      {"gofmt", "gofmt -s", "gofumpt", "goimports"},
	"vxc_parser": {"go/parser"},
	"vxtest":     {"go test"},
}

// Count is one tool and peer row of the matrix.
type Count struct {
	Tool        string `json:"tool"`
	Peer        string `json:"peer"`
	Version     string `json:"version,omitempty"`
	Scenarios   int    `json:"scenarios"`
	Equal       int    `json:"equal"`
	Divergences int    `json:"divergences"`
	Failures    int    `json:"failures"`
	Skipped     int    `json:"skipped"`
}

// Report is a whole run: the matrix rows, every cell, and the tools still pending.
type Report struct {
	Matrix  []Count             `json:"matrix"`
	Cells   map[string][]Cell   `json:"cells"`
	Pending map[string][]string `json:"pending"`
}

// Summarise counts the cells of one tool per peer.
func Summarise(tool string, peers []string, versions map[string]string, cells []Cell) []Count {
	var out []Count
	for _, p := range peers {
		c := Count{Tool: tool, Peer: p, Version: versions[p]}
		for _, cell := range cells {
			if cell.Peer != p {
				continue
			}
			c.Scenarios++
			switch cell.Status {
			case Equal:
				c.Equal++
			case Divergent:
				c.Divergences++
			case Fail:
				c.Failures++
			case Skip:
				c.Skipped++
			}
		}
		out = append(out, c)
	}
	return out
}

// Problems lists why the report must fail: any failure, a skip when peers are required, fewer than min equal scenarios.
func (r *Report) Problems(requirePeers bool, minEqual int) []string {
	var out []string
	for _, c := range r.Matrix {
		label := c.Tool + " vs " + c.Peer
		if c.Failures > 0 {
			out = append(out, fmt.Sprintf("%s: %d failures", label, c.Failures))
		}
		if requirePeers && c.Skipped > 0 {
			out = append(out, fmt.Sprintf("%s: %d skipped, %s is not installed", label, c.Skipped, c.Peer))
		}
		if c.Skipped == 0 && c.Equal < minEqual {
			out = append(out, fmt.Sprintf("%s: %d equal scenarios, fewer than %d", label, c.Equal, minEqual))
		}
	}
	return out
}

// WriteJSON writes the report as indented JSON.
func (r *Report) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", " ")
	return enc.Encode(r)
}

// WriteMarkdown writes the matrix, the pending tools, and every divergence and failure with its detail.
func (r *Report) WriteMarkdown(w io.Writer) error {
	var b strings.Builder
	b.WriteString("# Conformance matrix\n\n| Tool | Peer | Version | Scenarios | Equal | Listed divergences | Failures | Skipped |\n|---|---|---|---:|---:|---:|---:|---:|\n")
	for _, c := range r.Matrix {
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %d | %d | %d |\n", c.Tool, c.Peer, c.Version, c.Scenarios, c.Equal, c.Divergences, c.Failures, c.Skipped)
	}
	if len(r.Pending) > 0 {
		b.WriteString("\n## Pending\n\nNo suite runs for these tools yet: their module is not on main.\n\n")
		for _, t := range slices.Sorted(maps.Keys(r.Pending)) {
			fmt.Fprintf(&b, "- %s: %s\n", t, strings.Join(r.Pending[t], ", "))
		}
	}
	for _, tool := range slices.Sorted(maps.Keys(r.Cells)) {
		var notable []Cell
		for _, c := range r.Cells[tool] {
			if c.Status != Equal {
				notable = append(notable, c)
			}
		}
		if len(notable) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s: divergences, failures and skips\n\n", tool)
		for _, c := range notable {
			fmt.Fprintf(&b, "- `%s` vs %s: **%s**", c.Scenario, c.Peer, c.Status)
			if c.Divergence != "" {
				fmt.Fprintf(&b, " (%s)", c.Divergence)
			}
			b.WriteString("\n")
			if c.Detail != "" {
				fmt.Fprintf(&b, "\n  ```\n  %s\n  ```\n", strings.ReplaceAll(c.Detail, "\n", "\n  "))
			}
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
