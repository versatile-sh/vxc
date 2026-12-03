package config

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// GeneratedModes are the values of the generated key, golangci-lint's linters.exclusions.generated modes.
var GeneratedModes = []string{"strict", "lax", "disable"}

// NewCode is the new-code filter a file sets, as golangci-lint's issues.new, new-from-rev, new-from-merge-base,
// new-from-patch and whole-files; a new-code flag on the command line replaces all of it.
type NewCode struct {
	New, WholeFiles                   bool
	FromRev, FromMergeBase, FromPatch string
}

func (l *layer[O]) checkFilters(root *yaml.Node) []finding {
	var out []finding
	if l.Generated != "" && !slices.Contains(GeneratedModes, l.Generated) {
		out = append(out, finding{line: line(root, "generated"), msg: "generated must be one of " + strings.Join(GeneratedModes, ", ") + ", got " + l.Generated})
	}
	var set []string
	for _, k := range []struct {
		key string
		on  bool
	}{{"new", l.New != nil && *l.New}, {"new-from-rev", text(l.NewFromRev) != ""}, {"new-from-merge-base", text(l.NewFromMergeBase) != ""}, {"new-from-patch", text(l.NewFromPatch) != ""}} {
		if k.on {
			set = append(set, k.key)
		}
	}
	if len(set) > 1 {
		out = append(out, finding{line: line(root, set[1]), msg: "set only one of new, new-from-rev, new-from-merge-base and new-from-patch, got " + strings.Join(set, " and ")})
	}
	return out
}

func text(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (l *layer[O]) ownFilters(c *Config[O]) {
	c.Generated = l.Generated
	c.NewCode = NewCode{FromRev: text(l.NewFromRev), FromMergeBase: text(l.NewFromMergeBase), FromPatch: text(l.NewFromPatch)}
	c.newSet = l.NewFromRev != nil || l.NewFromMergeBase != nil || l.NewFromPatch != nil || l.New != nil
	if l.New != nil {
		c.NewCode.New = *l.New
	}
	if l.WholeFiles != nil {
		c.NewCode.WholeFiles, c.wholeSet = *l.WholeFiles, true
	}
}

func (c *Config[O]) overlayFilters(p *Config[O]) {
	if p.Generated != "" {
		c.Generated = p.Generated
	}
	if p.newSet {
		c.NewCode = NewCode{New: p.NewCode.New, FromRev: p.NewCode.FromRev, FromMergeBase: p.NewCode.FromMergeBase, FromPatch: p.NewCode.FromPatch, WholeFiles: c.NewCode.WholeFiles}
		c.newSet = true
	}
	if p.wholeSet {
		c.NewCode.WholeFiles, c.wholeSet = p.NewCode.WholeFiles, true
	}
}
