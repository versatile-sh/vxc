package config

import "slices"

// V1Formatters are the formatters of golangci-lint v1, in golangci-lint migrate's order.
var V1Formatters = []string{"gci", "gofmt", "gofumpt", "goimports"}

// V1DefaultExcludeDirs are the directory regexes golangci-lint v1 skips unless issues.exclude-dirs-use-default is false,
// which golangci-lint migrate writes into formatters.exclusions.paths.
var V1DefaultExcludeDirs = []string{"third_party$", "builtin$", "examples$"}

var v1FormatterPresets = map[string][]string{
	"gci":       {"format", "import"},
	"gofmt":     {"format"},
	"gofumpt":   {"format"},
	"goimports": {"format", "import"},
}

// V1EffectiveFormatters returns the formatters a golangci-lint v1 linters section turns on, as golangci-lint migrate
// derives them: every formatter under enable-all, else those named in enable or in one of the presets, less disable.
func V1EffectiveFormatters(enableAll bool, enable, disable, presets []string) []string {
	var out []string
	for _, f := range V1Formatters {
		on := enableAll || slices.Contains(enable, f) || slices.ContainsFunc(v1FormatterPresets[f], func(p string) bool { return slices.Contains(presets, p) })
		if on && !slices.Contains(disable, f) {
			out = append(out, f)
		}
	}
	return out
}
