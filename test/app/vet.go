package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

var goTestVet = []string{"atomic", "bools", "buildtag", "directive", "errorsas", "ifaceassert", "nilfunc", "printf", "slog", "stdversion", "stringintconv", "tests"}

var vxlintCovers = map[string][]string{
	"all":      {"errorsas", "printf"},
	"govet":    {"errorsas", "printf"},
	"errorsas": {"errorsas"},
	"printf":   {"printf"},
}

func vetFlag(mode, root string, goFlags []string) []string {
	if mode == "on" || slices.ContainsFunc(goFlags, func(f string) bool { return strings.HasPrefix(strings.TrimLeft(f, "-"), "vet") }) {
		return goFlags
	}
	var left []string
	if mode == "auto" {
		covered := typedCoverage(root)
		left = slices.DeleteFunc(slices.Clone(goTestVet), func(a string) bool { return slices.Contains(covered, a) })
	}
	if len(left) == len(goTestVet) {
		return goFlags
	}
	vet := "-vet=off"
	if len(left) > 0 {
		vet = "-vet=" + strings.Join(left, ",")
	}
	return append([]string{vet}, goFlags...)
}

func typedCoverage(root string) []string {
	var cfg struct {
		Typed []string `yaml:"typed"`
	}
	for _, name := range []string{".vxlint.yml", ".vxlint.yaml"} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		if yaml.Unmarshal(b, &cfg) != nil {
			return nil
		}
		var out []string
		for _, t := range cfg.Typed {
			out = append(out, vxlintCovers[t]...)
		}
		return out
	}
	return nil
}
