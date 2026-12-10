package playground_test

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/playground"
)

const messy = "package orders\n\nimport (\n\t\"strings\"\n\t\"fmt\"\n)\n\nfunc Join(a []string) string {\n\treturn fmt.Sprintf(\"%s\",   strings.Join(a[0:], \",\"))\n}\n"

func TestFormatRewritesAndIsStable(t *testing.T) {
	t.Parallel()
	all := playground.FormatOptions{Simplify: true, Fumpt: true, Imports: true}
	first := playground.Format(t.Context(), messy, all)
	if first.Err != "" || first.Out == messy {
		t.Fatalf("want a rewrite, got err %q and unchanged %v", first.Err, first.Out == messy)
	}
	second := playground.Format(t.Context(), first.Out, all)
	if second.Err != "" || second.Out != first.Out {
		t.Fatalf("want a fixed point, got err %q\n%s", second.Err, second.Out)
	}
}

func TestFormatReportsSyntaxErrorPosition(t *testing.T) {
	t.Parallel()
	got := playground.Format(t.Context(), "package orders\n\nfunc (", playground.FormatOptions{})
	if got.Err == "" || got.Line != 3 {
		t.Fatalf("want an error on line 3, got %+v", got)
	}
}

func TestLintFindsNoInitWithPosition(t *testing.T) {
	t.Parallel()
	got := playground.Lint("package orders\n\nfunc init() {}\n", []string{"no-init"})
	want := []playground.Finding{{Rule: "no-init", Message: "don't use `init` function", Line: 3, Col: 1}}
	if !slices.Equal(got.Findings, want) {
		t.Fatalf("got %+v, want %+v", got.Findings, want)
	}
}

func TestLintRunsOnlyEnabledRules(t *testing.T) {
	t.Parallel()
	if got := playground.Lint("package orders\n\nfunc init() {}\n", nil); len(got.Findings) != 0 {
		t.Fatalf("want no findings with no rule enabled, got %+v", got.Findings)
	}
}

func TestLintReportsSyntaxError(t *testing.T) {
	t.Parallel()
	got := playground.Lint("package orders\n\nfunc (", []string{"no-init"})
	if got.Err == "" || got.Line != 3 || got.Findings == nil {
		t.Fatalf("want an error on line 3 and an empty list, got %+v", got)
	}
}

func TestRulesLeaveOutRulesThatNeedAModule(t *testing.T) {
	t.Parallel()
	var names []string
	for _, r := range playground.Rules() {
		names = append(names, r.Name)
		if r.Summary == "" || r.Category == "" {
			t.Fatalf("rule %s has no summary or category", r.Name)
		}
	}
	for _, out := range []string{"layout", "deny-import", "import-policy", "file-header"} {
		if slices.Contains(names, out) {
			t.Fatalf("rule %s needs a module or a configuration and must not be offered", out)
		}
	}
	if !slices.Contains(names, "no-init") {
		t.Fatalf("no-init missing from %v", names)
	}
}
