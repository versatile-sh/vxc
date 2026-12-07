package migrate

import (
	"fmt"
	"strings"
)

// GoconstIgnoreStrings is the warning golangci-lint 2.15.0's config reader prints when a version 2 config sets
// linters.settings.goconst.ignore-strings, whether goconst runs or not.
const GoconstIgnoreStrings = `level=warning msg="[config_reader] The configuration option ` + "`linters.settings.goconst.ignore-strings`" + ` is deprecated, please use ` + "`linters.settings.goconst.ignore-string-values`" + `."`

func deprecations(m map[string]any) []string {
	if fmt.Sprint(fold(m, "version")) != "2" {
		return nil
	}
	linters, _ := fold(m, "linters").(map[string]any)
	settings, _ := fold(linters, "settings").(map[string]any)
	goconst, _ := fold(settings, "goconst").(map[string]any)
	switch v := fold(goconst, "ignore-strings").(type) {
	case nil, []any, map[string]any:
		return nil
	case string:
		if v == "" {
			return nil
		}
	}
	return []string{GoconstIgnoreStrings}
}

func fold(m map[string]any, key string) any {
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return v
		}
	}
	return nil
}
