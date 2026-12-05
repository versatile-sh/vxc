package wslv5

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestDefaultConfig(t *testing.T) {
	t.Parallel()
	dirs, err := os.ReadDir("testdata/src/default_config")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range dirs {
		t.Run(tc.Name(), func(t *testing.T) {
			t.Parallel()
			analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), newAnalyzer(defaultOptions()), filepath.Join("default_config", tc.Name()))
		})
	}
}

func TestDefaultAnalyzerIsTheDefaultConfig(t *testing.T) {
	t.Parallel()
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), Analyzer, filepath.Join("default_config", "if"))
}

func TestWithConfig(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		subdir   string
		configFn func(*options)
	}{
		{"no_check_decl", func(c *options) { c.Checks.Remove(kindDecl) }},
		{"whole_block", func(c *options) { c.AllowWholeBlock = true }},
		{"first_in_block_n1", func(c *options) { c.AllowFirstInBlock = true }},
		{"case_max_lines", func(c *options) { c.CaseMaxLines = 3 }},
		{"branch_max_lines", func(c *options) { c.BranchMaxLines = 5 }},
		{"exclusive_short_decl", func(c *options) { c.Checks.Add(kindAssignExclusive) }},
		{"assign_expr", func(c *options) { c.Checks.Add(kindAssignExpr) }},
		{"disable_all", func(c *options) { c.Checks = noCheckSet() }},
		{"err_only", func(c *options) { c.Checks = noCheckSet(); c.Checks.Add(kindErr) }},
		{"append_only", func(c *options) { c.Checks = noCheckSet(); c.Checks.Add(kindAppend) }},
		{"all_enabled", func(c *options) { c.Checks = allCheckSet(); c.CaseMaxLines = 1 }},
		{"after_block", func(c *options) {
			c.Checks = noCheckSet()
			c.Checks.Add(kindCaseTrailingNewline)
			c.Checks.Add(kindAfterBlock)
			c.CaseMaxLines = 1
		}},
		{"after_stmts", func(c *options) {
			c.Checks = noCheckSet()
			c.Checks.Add(kindAfterDecl)
			c.Checks.Add(kindAfterDefer)
			c.Checks.Add(kindAfterExpr)
			c.Checks.Add(kindAfterGo)
		}},
		{"after_decl_with_grouping", func(c *options) {
			c.Checks = noCheckSet()
			c.Checks.Add(kindDecl)
			c.Checks.Add(kindAfterDecl)
		}},
		{"cuddle_max_statements_2", func(c *options) { c.CuddleMaxStatements = 2 }},
		{"cuddle_max_statements_unlimited", func(c *options) { c.CuddleMaxStatements = 9999 }},
		{"cuddle_max_statements_whole_block", func(c *options) { c.CuddleMaxStatements = 9999; c.AllowWholeBlock = true }},
		{"cuddle_max_statements_zero", func(c *options) { c.CuddleMaxStatements = 0 }},
		{"cuddle_group", func(c *options) { c.Checks.Add(kindCuddleGroup) }},
		{"cuddle_group_max_2", func(c *options) { c.Checks.Add(kindCuddleGroup); c.CuddleMaxStatements = 2 }},
	} {
		t.Run(tc.subdir, func(t *testing.T) {
			t.Parallel()
			cfg := defaultOptions()
			tc.configFn(cfg)
			analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), newAnalyzer(cfg), filepath.Join("with_config", tc.subdir))
		})
	}
}

func TestSettingsReachTheOptions(t *testing.T) {
	b := func(v bool) *typedapi.LooseBool { x := typedapi.LooseBool(v); return &x }
	n := func(v int) *typedapi.LooseInt { x := typedapi.LooseInt(v); return &x }
	got, err := settingsOptions(typedapi.WslV5Settings{
		AllowFirstInBlock: b(false), AllowWholeBlock: b(true), BranchMaxLines: n(4), CaseMaxLines: n(3), CuddleMaxStatements: n(2),
		Default: "none", Enable: []string{"IF", "err"}, Disable: []string{"err"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.AllowFirstInBlock || !got.AllowWholeBlock || got.BranchMaxLines != 4 || got.CaseMaxLines != 3 || got.CuddleMaxStatements != 2 {
		t.Errorf("options %+v do not carry the settings", got)
	}
	if len(got.Checks) != 1 {
		t.Errorf("checks %v, want only if", got.Checks)
	}
	if _, ok := got.Checks[kindIf]; !ok {
		t.Errorf("checks %v, want if", got.Checks)
	}
	def, err := settingsOptions(typedapi.WslV5Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if !def.AllowFirstInBlock || def.AllowWholeBlock || def.BranchMaxLines != 2 || def.CaseMaxLines != 0 || def.CuddleMaxStatements != 1 || len(def.Checks) != len(defaultCheckSet()) {
		t.Errorf("default options %+v are not golangci-lint's", def)
	}
}

func TestUnknownChecksAndPresetsAreRejected(t *testing.T) {
	for _, s := range []typedapi.WslV5Settings{
		{Default: "some"},
		{Enable: []string{"nosuchcheck"}},
		{Disable: []string{"case-trailing-newline"}},
	} {
		if ValidChecks(s) {
			t.Errorf("ValidChecks(%+v) = true, want false", s)
		}
		if _, err := New(s); err == nil {
			t.Errorf("New(%+v) gave no error", s)
		}
	}
	if !ValidChecks(typedapi.WslV5Settings{Default: "ALL", Enable: []string{"Cuddle-Group"}}) {
		t.Error("ValidChecks rejects a preset and a check in another case, which wsl accepts")
	}
}

func TestReportsInPositionOrder(t *testing.T) {
	for range 5 {
		res := analysistest.Run(quiet{}, analysistest.TestData(), Analyzer, filepath.Join("default_config", "if"))
		for _, r := range res {
			for i := 1; i < len(r.Diagnostics); i++ {
				if r.Diagnostics[i-1].Pos >= r.Diagnostics[i].Pos {
					t.Fatalf("diagnostic %d at %d after one at %d", i, r.Diagnostics[i].Pos, r.Diagnostics[i-1].Pos)
				}
			}
		}
	}
}

type quiet struct{}

func (quiet) Errorf(string, ...any) {}
