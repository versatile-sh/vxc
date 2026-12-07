package optionparity

import (
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/native"
)

// Ported names the linters of native.Linters and native.Owned, which run vxc's own analyzer by default; the go vet
// passes are left out, as govet takes them as flags under govet.settings.
func Ported() map[string]bool {
	out := map[string]bool{}
	for _, l := range append(append([]native.Linter{}, native.Linters...), native.Owned...) {
		name := typed.Registry[l.Analyzer.Name].Linter
		if name == "" {
			name = l.Analyzer.Name
		}
		if name != "govet" {
			out[name] = true
		}
	}
	return out
}
