package nolint

import (
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/port"
)

// Options are the settings of nolintlint that vxlint honours, read from `options: nolint-unused` or from
// linters.settings.nolintlint of a golangci config.
type Options struct {
	AllowUnused        bool     `yaml:"allow-unused,omitempty"`
	RequireExplanation bool     `yaml:"require-explanation,omitempty"`
	RequireSpecific    bool     `yaml:"require-specific,omitempty"`
	AllowNoExplanation []string `yaml:"allow-no-explanation,omitempty"`
}

// Style reports whether Style can find anything with these options.
func (o Options) Style() bool { return o.RequireExplanation || o.RequireSpecific }

var candidate = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^//([ \t]*)nolint(?:[^A-Za-z0-9_]|$)`) })

var shape = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^//[ \t]*nolint(?::[ \t]*([A-Za-z0-9_-]+(?:[ \t]*,[ \t]*[A-Za-z0-9_-]+)*)[ \t]*|[ \t]*)(//.*)?$`)
})

// Style returns the findings of require-specific and require-explanation for the directives of f, in the wording of nolintlint:
// a directive that names no linter, or starts with all, and a directive with no explanation. A malformed directive gets neither.
func Style(fset *token.FileSet, f *ast.File, o Options) []port.Finding {
	if !o.Style() {
		return nil
	}
	var out []port.Finding
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if !strings.HasPrefix(c.Text, "//") || !strings.HasPrefix(strings.TrimLeft(c.Text[2:], " \t"), "nolint") {
				continue
			}
			text := strings.TrimSuffix(c.Text, "\r")
			m := candidate().FindStringSubmatch(text)
			if m == nil {
				continue
			}
			s := shape().FindStringSubmatch(text)
			if s == nil {
				continue
			}
			var names []string
			if s[1] != "" {
				for n := range strings.SplitSeq(s[1], ",") {
					names = append(names, strings.TrimSpace(n))
				}
			}
			pos := fset.PositionFor(c.Pos(), false)
			if o.RequireSpecific && (len(names) == 0 || names[0] == "all") {
				form := "//nolint"
				if m[1] != "" {
					form = "// nolint"
				}
				out = append(out, port.Finding{Pos: pos, Rule: Unused, Message: "directive `" + text + "` should mention specific linter such as `" + form + ":my-linter`"})
			}
			if o.RequireExplanation && !explained(s[2]) && !exempt(names, o.AllowNoExplanation) {
				base := text
				if i := strings.Index(text[2:], "//"); i >= 0 {
					base = text[:2+i]
				}
				out = append(out, port.Finding{Pos: pos, Rule: Unused, Message: "directive `" + text + "` should provide explanation such as `" + strings.TrimSpace(base) + " // this is why`"})
			}
		}
	}
	return out
}

func explained(tail string) bool { return strings.TrimSpace(strings.TrimPrefix(tail, "//")) != "" }

func exempt(names, allowed []string) bool {
	return len(names) > 0 && !slices.ContainsFunc(names, func(n string) bool { return !slices.Contains(allowed, n) })
}
