package host

import (
	"flag"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestGovetSettingsListTheFlagsOfEveryPass(t *testing.T) {
	var names []string
	for _, a := range GovetPasses {
		names = append(names, a.Name)
		var flags []string
		a.Flags.VisitAll(func(f *flag.Flag) { flags = append(flags, f.Name) })
		if !slices.Equal(typedapi.GovetSettings()[a.Name], flags) {
			t.Errorf("%s: GovetSettings %v, pass flags %v", a.Name, typedapi.GovetSettings()[a.Name], flags)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, typedapi.Members()["govet"]) {
		t.Errorf("passes %v, catalog %v", names, typedapi.Members()["govet"])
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
