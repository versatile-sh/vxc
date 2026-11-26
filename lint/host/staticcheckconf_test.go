package host

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"honnef.co/go/tools/config"
)

func TestConfigureStaticcheckReplacesTheConfFileLookup(t *testing.T) {
	run := config.Analyzer.Run
	defer func() { config.Analyzer.Run = run }()
	if _, err := ConfigureStaticcheck(map[string]any{"initialisms": []any{"API"}}); err != nil {
		t.Fatal(err)
	}
	res, err := config.Analyzer.Run(&analysis.Pass{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := res.(*config.Config)
	if !slices.Equal(cfg.Initialisms, []string{"API"}) {
		t.Errorf("initialisms = %v", cfg.Initialisms)
	}
	if !slices.Equal(cfg.HTTPStatusCodeWhitelist, config.DefaultConfig.HTTPStatusCodeWhitelist) {
		t.Errorf("an omitted key lost its default: %v", cfg.HTTPStatusCodeWhitelist)
	}
	if _, err := ConfigureStaticcheck(map[string]any{"nope": 1}); err == nil {
		t.Error("an unknown key was accepted")
	}
}
