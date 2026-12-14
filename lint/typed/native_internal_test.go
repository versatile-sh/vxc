package typed

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

func requiresIR(a *analysis.Analyzer, seen map[*analysis.Analyzer]bool) bool {
	if a == buildir.Analyzer {
		return true
	}
	if seen[a] {
		return false
	}
	seen[a] = true
	return slices.ContainsFunc(a.Requires, func(r *analysis.Analyzer) bool { return requiresIR(r, seen) })
}

func buildsUpstreamIR(a *analysis.Analyzer, seen map[*analysis.Analyzer]bool) bool {
	if a.Name == buildir.Analyzer.Name && a != buildir.Analyzer {
		return true
	}
	if seen[a] {
		return false
	}
	seen[a] = true
	return slices.ContainsFunc(a.Requires, func(r *analysis.Analyzer) bool { return buildsUpstreamIR(r, seen) })
}

func buildingUpstreamIR(t *testing.T, levers Levers) []string {
	t.Helper()
	all, err := Select(Names())
	if err != nil {
		t.Fatal(err)
	}
	out, _ := ported(Options{Analyzers: all, Levers: levers})
	var names []string
	for _, a := range out {
		if buildsUpstreamIR(a.Analyzer, map[*analysis.Analyzer]bool{}) {
			names = append(names, a.Name)
		}
	}
	slices.Sort(names)
	return names
}

func TestNoDefaultRunBuildsStaticchecksOwnIR(t *testing.T) {
	if len(native.AwaitingFlip) != 0 {
		t.Errorf("native.AwaitingFlip is %v after the IR flip: those checks run hosted and build staticcheck's IR", native.AwaitingFlip)
	}
	if got := buildingUpstreamIR(t, AllLevers()); len(got) != 0 {
		t.Errorf("a default run builds staticcheck's own IR for %v", got)
	}
	if len(buildingUpstreamIR(t, Levers{})) == 0 {
		t.Fatal("no hosted analyzer builds staticcheck's IR with the native lever off: the guard sees nothing")
	}
	ports := slices.Clone(native.Checks)
	for _, l := range native.Linters {
		ports = append(ports, l.Analyzer)
	}
	for _, a := range ports {
		if !requiresIR(a, map[*analysis.Analyzer]bool{}) {
			continue
		}
		if !buildsIR(Registry[a.Name].Analyzer) {
			t.Errorf("%s requires vxc's IR but its hosted analyzer builds no IR", a.Name)
		}
		as, err := Select([]string{a.Name})
		if err != nil {
			t.Fatal(err)
		}
		if out, _ := ported(Options{Analyzers: as, Levers: AllLevers()}); out[0].Analyzer != Registry[a.Name].Native {
			t.Errorf("%s requires vxc's IR but a default run keeps it hosted", a.Name)
		}
	}
}

func TestTheFactOnlyIRAnalyzersHaveNamesNoOtherIRAnalyzerTakes(t *testing.T) {
	var roots []*analysis.Analyzer
	for _, r := range Registry {
		roots = append(roots, r.Analyzer)
		if r.Native != nil {
			roots = append(roots, r.Native)
		}
	}
	for _, l := range native.Linters {
		roots = append(roots, l.Analyzer)
	}
	var building []*analysis.Analyzer
	for _, a := range closure(roots) {
		if !slices.Contains(irBuilders, a) && buildsIR(a) {
			building = append(building, a)
		}
	}
	for _, f := range irFactOnly {
		if !slices.Contains(building, f) {
			t.Errorf("the fact-only %s builds no IR or is not reachable from the registry", f.Name)
		}
		pair := Registry[f.Name]
		for _, a := range building {
			if a.Name == f.Name && !slices.Contains(irFactOnly, a) && a != pair.Analyzer && a != pair.Native {
				t.Errorf("%s is the name of a fact-only IR analyzer and of another analyzer that builds an IR, whose bodies a dependency would skip", f.Name)
			}
		}
	}
}

func TestEveryPortedCheckReplacesAHostedOne(t *testing.T) {
	if len(native.Checks) == 0 {
		t.Fatal("no ported check is registered")
	}
	for _, a := range native.Checks {
		r, ok := Registry[a.Name]
		if !ok || r.Linter == "" || r.Native != a || r.Analyzer == a {
			t.Errorf("%s: the registry holds no hosted analyzer with this port as its native one", a.Name)
		}
	}
	for _, l := range native.Linters {
		r, ok := Registry[l.Analyzer.Name]
		if !ok || r.Linter != l.Analyzer.Name && r.Linter != "govet" || r.Native != l.Analyzer || r.Analyzer == l.Analyzer || r.Configure == nil || r.NativeConfigure == nil {
			t.Errorf("%s: the registry holds no hosted linter with this port and its settings as its native one", l.Analyzer.Name)
		}
	}
	if got := Ported(); len(got) != len(native.Checks)+len(native.Linters) || !slices.IsSorted(got) {
		t.Errorf("Ported() = %v for %d checks and %d linters", got, len(native.Checks), len(native.Linters))
	}
}

func TestSettingsConfigureTheNativeAnalyzerToo(t *testing.T) {
	name := "unparam"
	as, err := Select([]string{name})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Configure(as, map[string]map[string]any{name: {"check-exported": true}})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Analyzer == Registry[name].Analyzer || got[0].Native == nil || got[0].Native == Registry[name].Native {
		t.Fatalf("settings left the hosted %p or the native %p analyzer as registered", got[0].Analyzer, got[0].Native)
	}
	out, _ := ported(Options{Analyzers: got, Levers: AllLevers()})
	if out[0].Analyzer != got[0].Native {
		t.Fatal("the native lever dropped the configured native analyzer")
	}
	if _, err := Configure(as, map[string]map[string]any{name: {"nope": true}}); err == nil {
		t.Fatal("an unknown setting was accepted")
	}
	hostedOnly := slices.Clone(as)
	hostedOnly[0].NativeConfigure = nil
	if _, err := Configure(hostedOnly, map[string]map[string]any{name: {"check-exported": true}}); err == nil || !strings.Contains(err.Error(), "takes no settings") {
		t.Fatalf("a native analyzer without settings was given settings: %v", err)
	}
}

func TestTheNativeLeverPicksTheAnalyzerAndSaltsTheKeys(t *testing.T) {
	nat := native.Checks[slices.IndexFunc(native.Checks, func(c *analysis.Analyzer) bool { return len(c.FactTypes) == 0 })]
	name := nat.Name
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
	if on.Analyzer != nat || off.Analyzer != Registry[name].Analyzer || kept.Analyzer != Registry[name].Analyzer {
		t.Fatalf("native lever on, off, kept hosted: %p %p %p; native %p, hosted %p", on.Analyzer, off.Analyzer, kept.Analyzer, nat, Registry[name].Analyzer)
	}
	if onSalt != "s;native:printf" || offSalt != "s" || keptSalt != "s;native:printf" {
		t.Fatalf("salts: native %q, hosted %q, kept hosted %q", onSalt, offSalt, keptSalt)
	}
	if as[0].Analyzer == nat || as[1].Analyzer == nat {
		t.Fatal("ported changed the analyzers it was given")
	}
}

func TestGovetSettingsOnAPortedPassBehaveAsOnTheHostedOne(t *testing.T) {
	passes := slices.Clone(native.Checks)
	for _, l := range native.Linters {
		passes = append(passes, l.Analyzer)
	}
	for _, a := range passes {
		if Registry[a.Name].Linter != "govet" {
			continue
		}
		t.Run(a.Name, func(t *testing.T) {
			as, err := Select([]string{a.Name})
			if err != nil {
				t.Fatal(err)
			}
			hosted := slices.Clone(as)
			hosted[0].Native = nil
			for _, s := range []map[string]any{{}, {"nope": true}} {
				settings := map[string]map[string]any{a.Name: s}
				want, wantErr := Configure(hosted, settings)
				got, gotErr := Configure(as, settings)
				if (wantErr == nil) != (gotErr == nil) || (wantErr != nil && wantErr.Error() != gotErr.Error()) {
					t.Fatalf("settings %v: hosted error %v, native error %v", s, wantErr, gotErr)
				}
				if gotErr == nil && (got[0].Native != a || got[0].Analyzer != want[0].Analyzer) {
					t.Fatalf("settings %v: the port or the hosted pass was dropped", s)
				}
			}
		})
	}
}

func TestACheckAwaitingTheIRFlipRunsHostedUnlessNativeIRIsOn(t *testing.T) {
	name := native.Checks[0].Name
	saved := native.AwaitingFlip
	t.Cleanup(func() { native.AwaitingFlip = saved })
	native.AwaitingFlip = append(slices.Clone(saved), name)
	as, err := Select([]string{name})
	if err != nil {
		t.Fatal(err)
	}
	levers := AllLevers()
	pick := func() (*analysis.Analyzer, string) {
		got, salt := ported(Options{Analyzers: as, Levers: levers})
		return got[0].Analyzer, salt + nativeReportSalt(got)
	}
	if got, salt := pick(); got != Registry[name].Analyzer || strings.Contains(salt, "native:") {
		t.Errorf("%s ran on its port by default while it awaits the IR flip (salt %q)", name, salt)
	}
	levers.NativeIR = true
	if got, salt := pick(); got != Registry[name].Native || !strings.Contains(salt, "native:"+name) {
		t.Errorf("%s did not run on its port with NativeIR on (salt %q)", name, salt)
	}
	levers.Native = false
	if got, _ := pick(); got != Registry[name].Analyzer {
		t.Errorf("%s ran on its port with the native lever off", name)
	}
}

func TestEveryCheckAwaitingTheIRFlipIsPorted(t *testing.T) {
	for _, name := range native.AwaitingFlip {
		if Registry[name].Native == nil {
			t.Errorf("%s awaits the IR flip but has no port in native.Checks", name)
		}
	}
}

func TestGovetAndStaticcheckRunEveryMemberNatively(t *testing.T) {
	for name, count := range map[string]int{"govet": 46, "staticcheck": 160} {
		if len(Members[name]) != count {
			t.Errorf("%s has %d members, want %d", name, len(Members[name]), count)
		}
		as, err := Select(Members[name])
		if err != nil {
			t.Fatal(err)
		}
		out, _ := ported(Options{Analyzers: as, Levers: AllLevers()})
		for i, a := range out {
			if a.Analyzer != as[i].Native || a.Analyzer == as[i].Analyzer {
				t.Errorf("%s still runs the hosted %s", name, as[i].Name)
			}
		}
	}
}
