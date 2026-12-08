package migrate_test

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/lint/migrate"
)

func TestDelegateConfigNarrowsOnlyTheLinters(t *testing.T) {
	v2 := map[string]any{"version": "2", "linters": map[string]any{"default": "all", "disable": []any{"x"}, "settings": map[string]any{"misspell": map[string]any{"locale": "US"}}}, "formatters": map[string]any{"enable": []any{"gofmt"}}}
	raw, err := migrate.DelegateConfig(v2, []string{"misspell", "gofmt"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := yaml.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	l := got["linters"].(map[string]any)
	if l["default"] != "none" || len(l["enable"].([]any)) != 1 || l["enable"].([]any)[0] != "misspell" || l["disable"] != nil || l["settings"] == nil || got["formatters"] == nil {
		t.Fatalf("v2 config %s", raw)
	}
	raw, err = migrate.DelegateConfig(map[string]any{"linters": map[string]any{"enable-all": true}}, []string{"gofmt"})
	if err != nil || !strings.Contains(string(raw), "disable-all: true") || strings.Contains(string(raw), "enable-all") {
		t.Fatalf("v1 config %s, %v", raw, err)
	}
}

func TestDelegateConfigDropsTheUsersOutputSettings(t *testing.T) {
	for _, cfg := range []map[string]any{
		{"version": "2", "output": map[string]any{"formats": map[string]any{"text": map[string]any{"path": "stdout"}}}},
		{"output": map[string]any{"format": "tab"}},
	} {
		raw, err := migrate.DelegateConfig(cfg, []string{"dogsled"})
		if err != nil || strings.Contains(string(raw), "output") {
			t.Fatalf("config %s, %v", raw, err)
		}
	}
}

func TestDelegateConfigDropsFormattersItDoesNotDelegate(t *testing.T) {
	cfg := map[string]any{"version": "2", "formatters": map[string]any{"enable": []any{"gofmt", "goimports", "gofumpt"}, "settings": map[string]any{"gofumpt": map[string]any{"extra-rules": true}}}}
	raw, err := migrate.DelegateConfig(cfg, []string{"misspell", "gofumpt"})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Formatters struct {
			Enable   []string
			Settings map[string]any
		}
	}
	if err := yaml.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Formatters.Enable) != 1 || got.Formatters.Enable[0] != "gofumpt" || got.Formatters.Settings["gofumpt"] == nil {
		t.Fatalf("formatters %+v in %s", got.Formatters, raw)
	}
}

func TestCustomPluginsNamesTheEnabledPluginLinters(t *testing.T) {
	v2 := map[string]any{"version": "2", "linters": map[string]any{"settings": map[string]any{"custom": map[string]any{"customlint": map[string]any{"type": "module"}}}}}
	if got := migrate.CustomPlugins(v2, []string{"errcheck", "customlint"}); len(got) != 1 || got[0] != "customlint" {
		t.Fatalf("v2: %v", got)
	}
	v1 := map[string]any{"linters-settings": map[string]any{"custom": map[string]any{"mylint": map[string]any{"path": "x.so"}}}}
	if got := migrate.CustomPlugins(v1, []string{"mylint"}); len(got) != 1 {
		t.Fatalf("v1: %v", got)
	}
	if got := migrate.CustomPlugins(v2, []string{"errcheck"}); len(got) != 0 {
		t.Fatalf("a declared but not enabled plugin is not reported: %v", got)
	}
}

func TestDelegateConfigNeverEnablesFix(t *testing.T) {
	for _, cfg := range []map[string]any{
		{"version": "2", "issues": map[string]any{"fix": true, "max-same-issues": 3}},
		{"issues": map[string]any{"fix": true, "max-same-issues": 3}},
	} {
		raw, err := migrate.DelegateConfig(cfg, []string{"wsl_v5"})
		if err != nil || strings.Contains(string(raw), "fix") || !strings.Contains(string(raw), "max-same-issues: 3") {
			t.Fatalf("config %s, %v", raw, err)
		}
		if cfg["issues"].(map[string]any)["fix"] != true {
			t.Fatal("DelegateConfig changed its input")
		}
	}
}
