package nolint

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/port"
)

// Options are the settings of nolintlint, read from `options: nolint-unused` or from linters.settings.nolintlint of a golangci config.
type Options struct {
	AllowUnused        bool     `yaml:"allow-unused,omitempty"`
	RequireExplanation bool     `yaml:"require-explanation,omitempty"`
	RequireSpecific    bool     `yaml:"require-specific,omitempty"`
	AllowNoExplanation []string `yaml:"allow-no-explanation,omitempty"`
}

// Style reports whether Judge can report anything beyond a malformed directive or an unused one with these options.
func (o Options) Style() bool { return o.RequireExplanation || o.RequireSpecific }

var candidate = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^//([ \t]*)nolint(?:[^A-Za-z0-9_]|$)`) })

var shape = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^//[ \t]*nolint(?::[ \t]*([A-Za-z0-9_-]+(?:[ \t]*,[ \t]*[A-Za-z0-9_-]+)*)[ \t]*|[ \t]*)(//.*)?$`)
})

const (
	seqLeading = iota + 1
	seqSpecific
	seqUnused
	seqExplanation = 1 << 20
)

// Judge returns the nolintlint findings of the file, per directive in the order leading space, malformed, specific, unused, explanation.
// active tells whether a written linter is enabled; complete is false when linters are unseen, so bare or all is never unused.
func (x *Index) Judge(o Options, active func(linter string) bool, complete bool) []port.Finding {
	var out []port.Finding
	ranges := map[*entry]span{}
	for _, s := range x.spans {
		ranges[s.entry] = s
	}
	for _, e := range x.entries {
		if !e.lint {
			continue
		}
		at := func(seq int, msg string) {
			out = append(out, port.Finding{Pos: e.pos, Rule: Unused, Message: msg, Seq: seq})
		}
		if e.blanks != "" {
			at(seqLeading, "directive `"+e.text+"` should be written without leading space as `//"+strings.TrimLeft(e.text[2:], " \t")+"`")
		}
		if e.malformed {
			at(seqLeading+1, "directive `"+e.text+"` should match `"+formOf(e.text)+"[:<comma-separated-linters>] [// <explanation>]`")
			continue
		}
		if o.RequireSpecific && (e.bare || len(e.names) > 0 && e.names[0].raw == "all") {
			form := "//nolint"
			if e.blanks != "" {
				form = "// nolint"
			}
			at(seqSpecific, "directive `"+e.text+"` should mention specific linter such as `"+form+":my-linter`")
		}
		if !o.AllowUnused {
			for i, msg := range x.unused(e, ranges, active, complete) {
				at(seqUnused+i, msg)
			}
		}
		if o.RequireExplanation && !e.explained && !exempt(e, o.AllowNoExplanation) {
			at(seqExplanation, "directive `"+e.text+"` should provide explanation such as `"+explainBase(e.text)+" // this is why`")
		}
	}
	return x.visible(out)
}

// Candidates reports whether nolintlint with o raises an issue that makes the golangci-lint nolint filter read the file:
// a misplaced, malformed or style issue, or an unused candidate for a bare directive or an enabled linter (active).
func (x *Index) Candidates(o Options, active func(linter string) bool) bool {
	for _, e := range x.entries {
		if !e.lint {
			continue
		}
		all := e.bare || len(e.names) > 0 && strings.HasPrefix(e.names[0].raw, "all")
		if e.blanks != "" || e.malformed || o.RequireSpecific && all || o.RequireExplanation && !e.explained && !exempt(e, o.AllowNoExplanation) {
			return true
		}
		if o.AllowUnused {
			continue
		}
		if all || slices.ContainsFunc(e.names, func(n name) bool { return !n.unknown && n.raw == strings.ToLower(n.raw) && active(n.raw) }) {
			return true
		}
	}
	return false
}

func (x *Index) visible(found []port.Finding) []port.Finding {
	kept := found[:0:0]
	for _, f := range found {
		if !x.hidden(f.Pos.Line) {
			kept = append(kept, f)
		}
	}
	return kept
}

func (x *Index) hidden(line int) bool {
	for _, s := range x.spans {
		if !s.entry.all && line >= s.from && line <= s.to && slices.ContainsFunc(s.entry.names, func(n name) bool { return strings.EqualFold(n.raw, "nolintlint") }) {
			return true
		}
	}
	return false
}

func (x *Index) unused(e *entry, ranges map[*entry]span, active func(string) bool, complete bool) []string {
	var out []string
	if e.bare || len(e.names) > 0 && e.names[0].raw == "all" {
		if complete && !e.usedAny && !x.immune(e, ranges, "") {
			out = append(out, "directive `"+e.text+"` is unused")
		}
		return out
	}
	for i, n := range e.names {
		if n.unknown || n.raw != strings.ToLower(n.raw) || (n.raw == "nolintlint" && !e.all) || n.raw == "all" || e.usedName[i] || !active(n.raw) || x.immune(e, ranges, n.raw) {
			continue
		}
		out = append(out, "directive `"+e.text+"` is unused for linter \""+n.raw+"\"")
	}
	return out
}

func (x *Index) immune(e *entry, ranges map[*entry]span, linter string) bool {
	for _, o := range x.entries {
		s, ok := ranges[o]
		if o == e || !ok || !o.usedAny || e.pos.Line < s.from || e.pos.Line > s.to {
			continue
		}
		if o.usedAll || linter == "" || o.usedNamed(linter) {
			return true
		}
	}
	return false
}

func (e *entry) usedNamed(linter string) bool {
	for i, n := range e.names {
		if e.usedName[i] && strings.ToLower(n.raw) == linter {
			return true
		}
	}
	return false
}

func formOf(text string) string {
	base := explainBase(text)
	if i := strings.Index(base, ":"); i >= 0 {
		return strings.TrimSpace(base[:i])
	}
	return base
}

func explainBase(text string) string {
	if i := strings.Index(text[2:], "//"); i >= 0 {
		text = text[:2+i]
	}
	return strings.TrimSpace(text)
}

func exempt(e *entry, allowed []string) bool {
	return len(e.names) > 0 && !slices.ContainsFunc(e.names, func(n name) bool { return n.raw == "all" || !slices.Contains(allowed, n.raw) })
}
