package migrate_test

import (
	"testing"

	"github.com/versatile-sh/vxc/fmt/config"
	"github.com/versatile-sh/vxc/fmt/migrate"
)

func TestMigrateGofumptPassesWhatGolangciPasses(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module example.com/x\n\ngo 1.23\n")
	write(t, dir, ".golangci.yml", "version: \"2\"\nformatters:\n  enable: [gofumpt]\n")
	res, err := migrate.Migrate(migrate.Find(dir))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse([]byte(res.Config))
	if err != nil {
		t.Fatal(err)
	}
	g := cfg.Settings.GoFumpt
	if !g.IgnoreGoMod || g.LangVersion != "go1.23" || g.ModulePath != "" {
		t.Errorf("gofumpt settings = %+v", g)
	}
	for _, n := range res.Notes {
		if n.Status == "partial" {
			t.Errorf("partial note left: %+v", n)
		}
	}
}
