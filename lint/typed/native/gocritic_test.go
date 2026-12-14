package native_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
)

func TestGocriticUpstreamCheckers(t *testing.T) {
	if !selected(t, "gocritic") {
		return
	}
	fixture := fixture{dir: filepath.Join("gocritic", "testdata"), version: "go1.22"}
	dir := fixture.module(t)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	rules := filepath.Join(dir, "ruleguard", "rules.go")
	custom := func(enable, disable string) map[string]any {
		return map[string]any{"disable-all": true, "enabled-checks": []any{"ruleguard"}, "settings": map[string]any{"ruleguard": map[string]any{"rules": rules, "failOn": "all", "enable": enable, "disable": disable}}}
	}
	for _, tc := range []struct {
		name     string
		settings map[string]any
	}{
		{"all", map[string]any{"enable-all": true}},
		{"params", map[string]any{"enable-all": true, "settings": map[string]any{
			"commentedoutcode":      map[string]any{"minlength": 1},
			"rangeExprCopy":         map[string]any{"sizeThreshold": 8, "skipTestFuncs": false},
			"rangeValCopy":          map[string]any{"sizeThreshold": 16, "skipTestFuncs": false},
			"tooManyResultsChecker": map[string]any{"maxResults": 1},
			"truncateCmp":           map[string]any{"skipArchDependent": false},
			"hugeParam":             map[string]any{"sizeThreshold": 8},
			"nestingReduce":         map[string]any{"bodyWidth": 1},
			"unnamedResult":         map[string]any{"checkExported": true},
		}}},
		{"custom", custom("<all>", "")},
		{"filtered", custom("#style,#experimental,sprintfConcat", "dynamicFmtString")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			as, err := typed.Select([]string{"gocritic"})
			if err != nil {
				t.Fatal(err)
			}
			as, err = typed.Configure(as, map[string]map[string]any{"gocritic": tc.settings})
			if err != nil {
				t.Fatal(err)
			}
			patterns := []string{"./..."}
			if tc.name == "custom" || tc.name == "filtered" {
				patterns = []string{"./ruleguard"}
			}
			verdicts, res := compareIn(t, dir, patterns, fixture.loader(t, dir), []pair{{want: as[0].Analyzer, got: as[0].Native}}, false)
			v := verdicts["gocritic"]
			for _, d := range v.diffs {
				t.Error(d)
			}
			t.Logf("%d diagnostics compared", v.compared)
			if v.compared == 0 {
				t.Fatal("no diagnostics compared")
			}
			if tc.name != "all" {
				return
			}
			seen := map[string]bool{}
			for _, f := range res.Findings {
				name, _, _ := strings.Cut(f.Message, ": ")
				if filepath.Base(filepath.Dir(f.Pos.Filename)) == name {
					seen[name] = true
				}
			}
			for _, e := range entries {
				name := e.Name()
				if e.IsDir() && name != "examplepkg" && name != "ruleguard" && !seen[name] {
					t.Errorf("no upstream findings for %s", name)
				}
			}
		})
	}
}

var gocriticOptIn = map[string]bool{
	"appendCombine":    true,
	"deferInLoop":      true,
	"dupImport":        true,
	"dupOption":        true,
	"emptyFallthrough": true,
	"evalOrder":        true,
	"filepathJoin":     true,
	"hexLiteral":       true,
	"octalLiteral":     true,
	"sloppyReassign":   true,
	"builtinShadow":    true,
	"hugeParam":        true,
	"importShadow":     true,
	"nestingReduce":    true,
	"paramTypeCombine": true,
	"ptrToRefParam":    true,
	"rangeValCopy":     true,
	"typeUnparen":      true,
	"unnamedResult":    true,
	"unnecessaryBlock": true,
}

func gocriticOptInNote(check, message string) bool {
	name, _, found := strings.Cut(message, ": ")
	return check == "gocritic" && found && gocriticOptIn[name]
}

func (f fixture) annotatedOptIn(t *testing.T, dir string) {
	t.Helper()
	if f.check != "gocritic" {
		return
	}
	for _, name := range slices.Sorted(maps.Keys(gocriticOptIn)) {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			continue
		}
		t.Run("enabled-"+name, func(t *testing.T) {
			settings := map[string]map[string]any{"gocritic": {"enabled-checks": []any{name}}}
			as, err := typed.Select([]string{"gocritic"})
			if err != nil {
				t.Fatal(err)
			}
			as, err = typed.Configure(as, settings)
			if err != nil {
				t.Fatal(err)
			}
			verdicts, res := compareIn(t, dir, []string{"./" + name + "/..."}, f.loader(t, dir), []pair{{want: as[0].Analyzer, got: as[0].Native}}, false)
			for n, v := range verdicts {
				for _, d := range v.diffs {
					t.Errorf("%s: %s", n, d)
				}
			}
			own := func(message string) bool { return strings.HasPrefix(message, name+": ") }
			reported := false
			for _, fd := range res.Findings {
				reported = reported || own(fd.Message)
			}
			if !reported {
				t.Errorf("%s reported nothing on its own test data of upstream", name)
			}
			annotatedWhere(t, filepath.Join(dir, name), f.check, res, own)
		})
	}
}
