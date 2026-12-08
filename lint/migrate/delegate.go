package migrate

import (
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/kit/golangcisettings"
)

// Formatters are golangci-lint v2's formatters, which it runs from the formatters section instead of the linters list.
var Formatters = []string{"gci", "gofmt", "gofumpt", "goimports", "golines", "swaggo"}

// Read decodes a golangci-lint config of any of its four formats.
func Read(path string) (map[string]any, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	m, err := decode(path, data)
	if m == nil && err == nil {
		m = map[string]any{}
	}
	return m, err
}

// V2 reports whether a decoded golangci-lint config is of version 2.
func V2(cfg map[string]any) bool {
	return golangcisettings.Version(cfg) == "2"
}

// CustomPlugins returns the linters, among names, that the config declares as golangci-lint custom plugins
// (`linters.settings.custom` in version 2, `linters-settings.custom` in version 1), in names' order.
func CustomPlugins(cfg map[string]any, names []string) []string {
	var custom map[string]any
	if l, ok := cfg["linters"].(map[string]any); ok {
		if s, ok := l["settings"].(map[string]any); ok {
			custom, _ = s["custom"].(map[string]any)
		}
	}
	if custom == nil {
		if s, ok := cfg["linters-settings"].(map[string]any); ok {
			custom, _ = s["custom"].(map[string]any)
		}
	}
	var out []string
	for _, n := range names {
		if _, ok := custom[n]; ok {
			out = append(out, n)
		}
	}
	return out
}

// DelegateConfig returns cfg as YAML with its linter selection narrowed to linters and, in version 2, its formatters
// to those named in linters, and without issues.fix, so golangci-lint never rewrites a file; the rest stays as it is.
func DelegateConfig(cfg map[string]any, linters []string) ([]byte, error) {
	out := map[string]any{}
	for k, v := range cfg {
		out[k] = v
	}
	l, _ := cfg["linters"].(map[string]any)
	nl := map[string]any{}
	for k, v := range l {
		nl[k] = v
	}
	for _, k := range []string{"default", "enable", "disable", "enable-all", "disable-all", "presets", "fast"} {
		delete(nl, k)
	}
	if V2(cfg) {
		nl["default"] = "none"
		nl["enable"] = slices.DeleteFunc(slices.Clone(linters), func(n string) bool { return slices.Contains(Formatters, n) })
		if f, ok := cfg["formatters"].(map[string]any); ok {
			nf := map[string]any{}
			for k, v := range f {
				nf[k] = v
			}
			enabled, _ := f["enable"].([]any)
			nf["enable"] = slices.DeleteFunc(slices.Clone(enabled), func(n any) bool { s, _ := n.(string); return !slices.Contains(linters, s) })
			out["formatters"] = nf
		}
	} else {
		nl["disable-all"] = true
		nl["enable"] = linters
	}
	out["linters"] = nl
	if is, ok := cfg["issues"].(map[string]any); ok {
		ni := map[string]any{}
		for k, v := range is {
			ni[k] = v
		}
		delete(ni, "fix")
		out["issues"] = ni
	}
	delete(out, "output")
	return yaml.Marshal(out)
}
