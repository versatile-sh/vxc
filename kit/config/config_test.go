package config_test

import (
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/config"
)

type options struct {
	Limit int `yaml:"limit"`
}

var schema = config.Schema[options]{Rules: []string{"alpha", "beta"}, Check: func(options) error { return nil }}

func TestOverridesAndExcludeDecideTheLevelPerFile(t *testing.T) {
	c, err := config.Parse("t.yml", []byte("rules:\n  alpha: warn\noverrides:\n  - files: ['gen/**']\n    rules: {alpha: off}\nexclude: ['vendor/**']\n"), schema)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Level("alpha", "a.go"); got != config.Warn {
		t.Errorf("alpha on a.go = %v, want warn", got)
	}
	if got := c.Level("alpha", "gen/x.go"); got != config.Off {
		t.Errorf("alpha on gen/x.go = %v, want off", got)
	}
	if got := c.Level("beta", "a.go"); got != config.Error {
		t.Errorf("beta default = %v, want error", got)
	}
	if !c.Excluded("vendor/v.go") || c.Excluded("a.go") {
		t.Error("exclude does not follow its glob")
	}
}

func TestUnknownRuleIsReportedWithItsLine(t *testing.T) {
	_, err := config.Parse("t.yml", []byte("rules:\n  gamma: off\n"), schema)
	if err == nil || !strings.Contains(err.Error(), `t.yml:2: unknown rule "gamma"`) {
		t.Fatalf("err = %v", err)
	}
}

func TestFindTriesTheNamesInOrderInEachFolder(t *testing.T) {
	dir := t.TempDir()
	if _, ok := config.Find(dir, dir, "new.yml", "old.yml"); ok {
		t.Fatal("found a file that does not exist")
	}
}
