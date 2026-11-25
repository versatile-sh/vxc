package typed

import (
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native"
)

func TestEveryPortedCheckReplacesAHostedOne(t *testing.T) {
	if len(native.Checks) == 0 {
		t.Fatal("no ported check is registered")
	}
	for _, a := range native.Checks {
		r, ok := Registry[a.Name]
		if !ok || r.Linter != "staticcheck" || r.Native != a || r.Analyzer == a {
			t.Errorf("%s: the registry holds no hosted staticcheck analyzer with this port as its native one", a.Name)
		}
	}
	if got := Ported(); len(got) != len(native.Checks) || !slices.IsSorted(got) {
		t.Errorf("Ported() = %v for %d checks", got, len(native.Checks))
	}
}

func TestTheNativeLeverPicksTheAnalyzerAndSaltsTheKeys(t *testing.T) {
	name := native.Checks[0].Name
	as, err := Select([]string{name, "printf"})
	if err != nil {
		t.Fatal(err)
	}
	pick := func(o Options) (*Analyzer, string) {
		out, salt := ported(o)
		return &out[slices.IndexFunc(out, func(a Analyzer) bool { return a.Name == name })], salt
	}
	on, onSalt := pick(Options{Analyzers: as, Levers: AllLevers(), Settings: "s"})
	off, offSalt := pick(Options{Analyzers: as, Levers: Levers{}, Settings: "s"})
	kept, keptSalt := pick(Options{Analyzers: as, Levers: AllLevers(), Settings: "s", Hosted: []string{name}})
	if on.Analyzer != native.Checks[0] || off.Analyzer != Registry[name].Analyzer || kept.Analyzer != Registry[name].Analyzer {
		t.Fatalf("native lever on, off, kept hosted: %p %p %p; native %p, hosted %p", on.Analyzer, off.Analyzer, kept.Analyzer, native.Checks[0], Registry[name].Analyzer)
	}
	if onSalt == offSalt || offSalt != "s" || keptSalt != "s" {
		t.Fatalf("salts: native %q, hosted %q, kept hosted %q", onSalt, offSalt, keptSalt)
	}
	if as[0].Analyzer == native.Checks[0] || as[1].Analyzer == native.Checks[0] {
		t.Fatal("ported changed the analyzers it was given")
	}
}
