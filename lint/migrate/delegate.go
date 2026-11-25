package migrate

import (
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"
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
	v, _ := cfg["version"].(string)
	return v == "2"
}

// DelegateConfig returns cfg as YAML with its linter selection narrowed to linters; settings, exclusions, issues, run
// options and, in version 2, the formatters section stay as they are.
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
	} else {
		nl["disable-all"] = true
		nl["enable"] = linters
	}
	out["linters"] = nl
	delete(out, "output")
	return yaml.Marshal(out)
}
