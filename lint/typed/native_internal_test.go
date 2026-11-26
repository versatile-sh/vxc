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

func TestTheChecksAwaitingTheIRFlipAreExactlyThoseThatBuildTheIR(t *testing.T) {
	var reads []string
	for _, a := range native.Checks {
		if requiresIR(a, map[*analysis.Analyzer]bool{}) {
			reads = append(reads, a.Name)
		}
	}
	slices.Sort(reads)
	waiting := slices.Sorted(slices.Values(native.AwaitingFlip))
	if !slices.Equal(reads, waiting) {
		t.Errorf("the checks that require vxc's IR are %v, native.AwaitingFlip is %v", reads, waiting)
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
		if !ok || r.Linter != l.Analyzer.Name || r.Native != l.Analyzer || r.Analyzer == l.Analyzer || r.Configure == nil || r.NativeConfigure == nil {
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
	if got, salt := ported(Options{Analyzers: as, Levers: levers}); got[0].Analyzer != Registry[name].Analyzer || strings.Contains(salt, "native:") {
		t.Errorf("%s ran on its port by default while it awaits the IR flip (salt %q)", name, salt)
	}
	levers.NativeIR = true
	if got, salt := ported(Options{Analyzers: as, Levers: levers}); got[0].Analyzer != Registry[name].Native || !strings.Contains(salt, "native:"+name) {
		t.Errorf("%s did not run on its port with NativeIR on (salt %q)", name, salt)
	}
	levers.Native = false
	if got, _ := ported(Options{Analyzers: as, Levers: levers}); got[0].Analyzer != Registry[name].Analyzer {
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
