package typed

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/versatile-sh/vxc/tools/staticcheck/quickfix"
	"github.com/versatile-sh/vxc/tools/staticcheck/simple"
	"github.com/versatile-sh/vxc/tools/staticcheck/staticcheck"
	"github.com/versatile-sh/vxc/tools/staticcheck/stylecheck"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/rules/nonlatinliteral"
	"github.com/versatile-sh/vxc/lint/rules/slogstyle"
	"github.com/versatile-sh/vxc/lint/typed/errstring"
	"github.com/versatile-sh/vxc/lint/typed/internal/checkexpr"
	"github.com/versatile-sh/vxc/lint/typed/native"
	nativeconfig "github.com/versatile-sh/vxc/lint/typed/native/config"
	"github.com/versatile-sh/vxc/lint/typed/native/wrapcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/zerologlint"
	"github.com/versatile-sh/vxc/lint/typed/noskipenv"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer is an analyzer the engine can run; a package importing none of Imports (nil: any; ImportsFor: by settings)
// gets no finding. Native is the vxc port, built by NativeConfigure, or by NativeConfigureAt for a run in a workdir.
type Analyzer struct {
	*analysis.Analyzer
	Imports           []string
	ImportsFor        func(settings map[string]any) []string
	Linter            string
	Configure         func(settings map[string]any) (*analysis.Analyzer, error)
	Native            *analysis.Analyzer
	NativeConfigure   func(settings map[string]any) (*analysis.Analyzer, error)
	NativeConfigureAt func(settings map[string]any, workdir string) (*analysis.Analyzer, error)
}

// Registry lists every analyzer vxlint can run, by name: the go vet passes and staticcheck checks golangci-lint's govet
// and staticcheck run, two of go-lint, and the golangci-lint linters of package host.
var Registry = registry()

// Members lists every registered analyzer of a linter (govet, staticcheck, versatile, a host linter), sorted.
var Members = members()

// Groups names the analyzers a linter runs with no settings, as typedapi.Groups does.
var Groups = typedapi.Groups

var slogImports = []string{"log/slog"}

var vetImports = map[string][]string{"errorsas": {"errors"}, "lostcancel": {"context"}}

func registry() map[string]Analyzer {
	r := map[string]Analyzer{
		errstring.Analyzer.Name:   {Analyzer: errstring.Analyzer},
		noskipenv.Analyzer.Name:   {Analyzer: noskipenv.Analyzer, Imports: []string{"testing"}},
		nonlatinliteral.Name:      {Analyzer: nonlatinliteral.Analyzer, Linter: nonlatinliteral.Name, Configure: nonlatinliteral.Configure},
		wrapcheck.Analyzer.Name:   {Analyzer: wrapcheck.Analyzer, Linter: wrapcheck.Analyzer.Name, Configure: wrapcheck.Configure},
		slogstyle.Analyzer.Name:   {Analyzer: slogstyle.Analyzer, Imports: slogImports, ImportsFor: slogstyle.Imports, Linter: slogstyle.Analyzer.Name, Configure: slogstyle.Configure},
		zerologlint.Analyzer.Name: {Analyzer: zerologlint.Analyzer, Linter: zerologlint.Analyzer.Name},
	}
	for _, a := range host.GovetPasses {
		r[a.Name] = Analyzer{Analyzer: a, Imports: vetImports[a.Name], Linter: "govet", Configure: func(m map[string]any) (*analysis.Analyzer, error) { return host.ConfigureGovet(a, m) }}
	}
	for _, l := range host.Linters {
		a := Analyzer{Analyzer: l.Analyzer, Linter: l.Name, Configure: l.Configure}
		if l.Name == "exptostd" {
			a.Imports = []string{"golang.org/x/exp/maps", "golang.org/x/exp/slices", "golang.org/x/exp/constraints"}
		}
		r[l.Name] = a
	}
	for _, a := range slices.Concat(staticcheck.Analyzers, simple.Analyzers, stylecheck.Analyzers, quickfix.Analyzers) {
		check := a.Analyzer
		switch check.Name {
		case "QF1005", "QF1011", "ST1023":
			check = checkexpr.Guard(check)
		}
		r[check.Name] = Analyzer{Analyzer: check, Linter: "staticcheck"}
	}
	for _, a := range native.Checks {
		hosted := r[a.Name]
		hosted.Native = a
		r[a.Name] = hosted
	}
	for _, l := range native.Owned {
		r[l.Analyzer.Name] = Analyzer{Analyzer: l.Analyzer, Linter: l.Analyzer.Name, Configure: l.Configure}
	}
	for _, l := range native.Linters {
		hosted := r[l.Analyzer.Name]
		hosted.Native, hosted.NativeConfigure, hosted.NativeConfigureAt = l.Analyzer, l.Configure, l.ConfigureAt
		r[l.Analyzer.Name] = hosted
	}
	return r
}

func ported(opts Options) ([]Analyzer, string) {
	out, salt := slices.Clone(opts.Analyzers), opts.Settings
	for i, a := range out {
		if a.Native != nil && opts.Levers.Native && !slices.Contains(opts.Hosted, a.Name) && (opts.Levers.NativeIR || !slices.Contains(native.AwaitingFlip, a.Name)) {
			out[i].Analyzer = a.Native
			if len(a.Native.FactTypes) > 0 {
				salt += ";native:" + a.Name
			}
		}
	}
	return out, salt
}

func nativeReportSalt(as []Analyzer) string {
	var b strings.Builder
	for _, a := range as {
		if a.Analyzer == a.Native && a.Native != nil && len(a.Native.FactTypes) == 0 {
			b.WriteString(";native:")
			b.WriteString(a.Name)
		}
	}
	return b.String()
}

func members() map[string][]string {
	out := map[string][]string{}
	for n, a := range Registry {
		g := a.Linter
		if g == "" {
			g = "versatile"
		}
		out[g] = append(out[g], n)
	}
	for _, names := range out {
		sort.Strings(names)
	}
	return out
}

// Ported returns the names of the staticcheck checks and hosted linters that have a vxc-owned analyzer, in order.
func Ported() []string {
	out := make([]string, 0, len(native.Checks)+len(native.Linters))
	for _, a := range native.Checks {
		out = append(out, a.Name)
	}
	for _, l := range native.Linters {
		out = append(out, l.Analyzer.Name)
	}
	sort.Strings(out)
	return out
}

// Names returns the registered analyzer names in order.
func Names() []string {
	out := make([]string, 0, len(Registry))
	for n := range Registry {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Select returns the analyzers named, a group's analyzers for its name (govet, staticcheck, versatile), all of them for
// "all", or an error naming an unknown one.
func Select(names []string) ([]Analyzer, error) {
	if slices.Contains(names, "all") {
		names = Names()
	}
	var expanded []string
	for _, n := range names {
		if g, ok := Groups()[n]; ok {
			expanded = append(expanded, g...)
		} else {
			expanded = append(expanded, n)
		}
	}
	var out []Analyzer
	for _, n := range expanded {
		a, ok := Registry[n]
		if !ok {
			return nil, fmt.Errorf("unknown typed analyzer %q; known: the groups govet, staticcheck and versatile, or one of %s", n, strings.Join(Names(), ", "))
		}
		if !slices.ContainsFunc(out, func(b Analyzer) bool { return b.Name == n }) {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b Analyzer) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

func closure(as []*analysis.Analyzer) []*analysis.Analyzer {
	var out []*analysis.Analyzer
	seen := map[*analysis.Analyzer]bool{}
	var add func(*analysis.Analyzer)
	add = func(a *analysis.Analyzer) {
		if seen[a] {
			return
		}
		seen[a] = true
		for _, r := range a.Requires {
			add(r)
		}
		out = append(out, a)
	}
	for _, a := range as {
		add(a)
	}
	return out
}

func factAnalyzers(as []*analysis.Analyzer) []*analysis.Analyzer {
	var with []*analysis.Analyzer
	for _, a := range closure(as) {
		if len(a.FactTypes) > 0 {
			with = append(with, a)
		}
	}
	return closure(with)
}

func settingsFailure(name string, err error) error {
	code := 3
	if name == "revive" || strings.HasPrefix(name, "import") {
		code = 7
	}
	return &typedapi.ExitError{Code: code, Err: err}
}

// SetWorkdir sets the directory the hosted dupl and goconst name the other copy of a duplicate relative to.
func SetWorkdir(dir string) {
	host.SetWorkdir(dir)
}

// Configure replaces each analyzer that settings names, and its native analyzer, with the ones its settings build, for
// a run in the working directory of the process; the hosted staticcheck half travels in Options.Staticcheck.
func Configure(as []Analyzer, settings map[string]map[string]any) ([]Analyzer, error) {
	return ConfigureAt(as, settings, "")
}

// ConfigureAt is Configure for a run in workdir: the native analyzers that name files relative to the working
// directory name them relative to workdir.
func ConfigureAt(as []Analyzer, settings map[string]map[string]any, workdir string) ([]Analyzer, error) {
	out := slices.Clone(as)
	for i := range out {
		if _, named := settings[out[i].Name]; !named && out[i].NativeConfigureAt != nil {
			a, err := out[i].NativeConfigureAt(nil, workdir)
			if err != nil {
				return nil, settingsFailure(out[i].Name, err)
			}
			out[i].Native = a
		}
		if _, named := settings[out[i].Name]; !named && out[i].Configure != nil {
			if _, err := out[i].Configure(nil); err != nil {
				return nil, settingsFailure(out[i].Name, err)
			}
			if out[i].NativeConfigure != nil && out[i].Linter == "govet" {
				if _, err := out[i].NativeConfigure(nil); err != nil {
					return nil, settingsFailure(out[i].Name, err)
				}
			}
		}
	}
	for name, s := range settings {
		if name == "staticcheck" {
			st, _, err := host.StaticcheckConfig(s)
			if err != nil {
				return nil, err
			}
			fixed := nativeconfig.Fixed(nativeconfig.Settings(st.Initialisms, st.DotImportWhitelist, st.HTTPStatusCodeWhitelist))
			for i := range out {
				if out[i].Native != nil {
					out[i].Native = nativeconfig.With(out[i].Native, fixed)
				}
			}
			continue
		}
		i := slices.IndexFunc(out, func(a Analyzer) bool { return a.Name == name })
		switch {
		case i < 0:
			continue
		case out[i].Configure == nil:
			return nil, fmt.Errorf("typed analyzer %s takes no settings", name)
		}
		a, err := out[i].Configure(s)
		if err != nil {
			return nil, settingsFailure(name, err)
		}
		out[i].Analyzer = a
		if out[i].ImportsFor != nil {
			out[i].Imports = out[i].ImportsFor(s)
		}
		if out[i].Native == nil {
			continue
		}
		if out[i].NativeConfigure == nil && out[i].Linter == "govet" && len(s) == 0 {
			continue
		}
		if out[i].NativeConfigure == nil {
			return nil, fmt.Errorf("the native typed analyzer %s takes no settings", name)
		}
		if out[i].NativeConfigureAt != nil {
			out[i].Native, err = out[i].NativeConfigureAt(s, workdir)
		} else {
			out[i].Native, err = out[i].NativeConfigure(s)
		}
		if err != nil {
			return nil, settingsFailure(name, err)
		}
	}
	return out, nil
}
