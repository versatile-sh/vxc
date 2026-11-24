package host

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestGovetFlagsAcceptTheFlagsOfThePassAndRefuseOthers(t *testing.T) {
	got, err := GovetFlags("printf", map[string]any{"funcs": []any{"a.F", "b.G"}})
	if err != nil || got["funcs"] != "a.F,b.G" {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := GovetFlags("shadow", map[string]any{"nope": true}); err == nil {
		t.Error("an unknown setting was accepted")
	}
	if _, err := GovetFlags("nosuchpass", nil); err == nil {
		t.Error("an unknown pass was accepted")
	}
}

func TestConfigureGovetSetsThePassFlag(t *testing.T) {
	i := slices.IndexFunc(GovetPasses, func(a *analysis.Analyzer) bool { return a.Name == "shadow" })
	a := GovetPasses[i]
	defer a.Flags.Set("strict", "false")
	if _, err := ConfigureGovet(a, map[string]any{"strict": true}); err != nil {
		t.Fatal(err)
	}
	if v := a.Flags.Lookup("strict").Value.String(); v != "true" {
		t.Errorf("strict = %s", v)
	}
}
