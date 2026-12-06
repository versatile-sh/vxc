package golangcisettings

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/golangcisettings/internal/upstream/mitchellh/mapstructure"
)

var formatterNames = []string{"gci", "gofmt", "gofumpt", "goimports", "golines", "swaggo"}

func validateV2(doc map[string]any) error {
	run, output := object(doc, "run"), object(doc, "output")
	linters, formatters, severity := object(doc, "linters"), object(doc, "formatters"), object(doc, "severity")
	named := slices.Concat(texts(linters["enable"]), texts(linters["disable"]))
	if slices.Contains(named, "typecheck") {
		return errors.New("typecheck is not a linter, it cannot be enabled or disabled")
	}
	if mode := text(run["relative-path-mode"]); mode != "" && !slices.Contains([]string{"gomod", "gitroot", "cfg", "wd"}, mode) {
		return fmt.Errorf("get base path: unknown relative path mode: %s", mode)
	}
	if mode := text(run["modules-download-mode"]); mode != "" && !slices.Contains([]string{"mod", "readonly", "vendor"}, mode) {
		return fmt.Errorf("invalid modules download path %s, only (mod|readonly|vendor) allowed", mode)
	}
	order := texts(output["sort-order"])
	all := strings.Join(order, " ")
	for _, o := range order {
		if strings.Count(all, o) > 1 {
			return fmt.Errorf("the sort-order name %q is repeated several times", o)
		}
		if !slices.Contains([]string{"linter", "file", "severity"}, o) {
			return fmt.Errorf("unsupported sort-order name %q", o)
		}
	}
	if mode := text(output["path-mode"]); mode != "" && mode != "abs" {
		return fmt.Errorf("unsupported output path mode %q", mode)
	}
	exclusions := object(linters, "exclusions")
	for i, r := range rules(exclusions["rules"]) {
		if err := validateRule(r, 2); err != nil {
			return fmt.Errorf("error in exclude rule #%d: %w", i, err)
		}
	}
	for _, p := range texts(exclusions["presets"]) {
		if !slices.Contains([]string{"comments", "std-error-handling", "common-false-positives", "legacy"}, p) {
			return fmt.Errorf("invalid preset: %s", p)
		}
	}
	for _, n := range named {
		if slices.Contains(formatterNames, n) {
			return fmt.Errorf("%s is a formatter", n)
		}
	}
	for _, n := range texts(formatters["enable"]) {
		if !slices.Contains(formatterNames, n) {
			return fmt.Errorf("%s is not a formatter", n)
		}
	}
	severityRules := rules(severity["rules"])
	if len(severityRules) > 0 && text(severity["default"]) == "" {
		return errors.New("can't set severity rule option: no default severity defined")
	}
	for i, r := range severityRules {
		err := validateRule(r, 1)
		if r.Severity == "" {
			err = errors.New("severity should be set")
		}
		if err != nil {
			return fmt.Errorf("error in severity rule #%d: %w", i, err)
		}
	}
	return nil
}

type rule struct {
	Linters    []string `mapstructure:"linters"`
	Path       string   `mapstructure:"path"`
	PathExcept string   `mapstructure:"path-except"`
	Text       string   `mapstructure:"text"`
	Source     string   `mapstructure:"source"`
	Severity   string   `mapstructure:"severity"`
}

func validateRule(r rule, minConditions int) error {
	path, except, txt, source := r.Path, r.PathExcept, r.Text, r.Source
	for _, re := range []struct{ name, value string }{{"path", path}, {"path-except", except}, {"text", txt}, {"source", source}} {
		if re.value == "" {
			continue
		}
		if _, err := regexp.Compile(re.value); err != nil {
			return fmt.Errorf("invalid %s regex: %w", re.name, err)
		}
	}
	if path != "" && except != "" {
		return errors.New("path and path-except should not be set at the same time")
	}
	conditions := 0
	for _, set := range []bool{len(r.Linters) > 0, path != "" || except != "", txt != "", source != ""} {
		if set {
			conditions++
		}
	}
	if conditions < minConditions {
		return fmt.Errorf("at least %d of (text, source, path[-except], linters) should be set", minConditions)
	}
	return nil
}

func object(m map[string]any, key string) map[string]any {
	out, _ := m[key].(map[string]any)
	return out
}

func rules(v any) []rule {
	list, _ := v.([]any)
	c, err := load()
	if err != nil {
		return nil
	}
	out := make([]rule, 0, len(list))
	for _, e := range list {
		var r rule
		if dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{WeaklyTypedInput: true, DecodeHook: c.hook(), Result: &r}); err == nil {
			_ = dec.Decode(e)
		}
		out = append(out, r)
	}
	return out
}

func texts(v any) []string {
	if v == nil {
		return nil
	}
	out, _ := Strings(v)
	return out
}

func text(v any) string {
	var out string
	if v != nil && mapstructure.WeakDecode(v, &out) != nil {
		return ""
	}
	return out
}
