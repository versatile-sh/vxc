package migrate_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/config"
	"github.com/versatile-sh/vxc/fmt/migrate"
)

func write(t *testing.T, dir, name, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateV2KeepsEverySupportedSetting(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".golangci.yml", `version: "2"
run:
  go: "1.22"
formatters:
  enable: [gofmt, gofumpt, goimports, gci, golines]
  settings:
    gofmt:
      simplify: false
      rewrite-rules:
        - pattern: 'interface{}'
          replacement: 'any'
    gofumpt:
      extra-rules: true
    goimports:
      local-prefixes: [example.com/x]
    gci:
      sections: [standard, default, prefix(example.com)]
      custom-order: true
  exclusions:
    generated: strict
    paths: ['^gen/']
`)
	res, err := migrate.Migrate(migrate.Find(dir))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse([]byte(res.Config))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Enable, ","); got != "gofmt,gofumpt,goimports,gci,golines" {
		t.Errorf("enable = %s", got)
	}
	s := cfg.Settings
	switch {
	case *s.GoFmt.Simplify, len(s.GoFmt.RewriteRules) != 1, !s.GoFumpt.Extra.BalanceCalls, s.GoFumpt.LangVersion != "go1.22",
		s.GoImports.LocalPrefixes[0] != "example.com/x", !s.Gci.CustomOrder, len(s.Gci.Sections) != 3:
		t.Errorf("settings lost: %+v", s)
	}
	if cfg.Exclusions.Generated != "strict" || !cfg.Excluded("gen/a.go") {
		t.Errorf("exclusions lost: %+v", cfg.Exclusions)
	}
	var unsupported []string
	for _, n := range res.Notes {
		if n.Status == "unsupported" {
			unsupported = append(unsupported, n.Setting)
		}
	}
	if len(unsupported) != 0 {
		t.Errorf("unsupported = %v", unsupported)
	}
}

func TestMigrateV1ReadsFormatterLinters(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".golangci.toml", `[linters]
enable = ["gofumpt", "goimports", "errcheck"]
[linters-settings.goimports]
local-prefixes = "a.com,b.com"
`)
	res, err := migrate.Migrate(migrate.Find(dir))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse([]byte(res.Config))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(cfg.Enable, ",") != "gofumpt,goimports" || strings.Join(cfg.Settings.GoImports.LocalPrefixes, ",") != "a.com,b.com" {
		t.Errorf("got %+v", cfg)
	}
}

func TestRunIsADryRunAndRefusesToOverwrite(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".golangci.json", `{"version": "2", "formatters": {"enable": ["gofmt"]}}`)
	var out, errOut bytes.Buffer
	if err := migrate.Run([]string{dir}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, config.FileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a dry run wrote the file")
	}
	if err := migrate.Run([]string{"-write", dir}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if err := migrate.Run([]string{"-write", dir}, &out, &errOut); err == nil {
		t.Fatal("overwrote without -force")
	}
	if err := migrate.Run([]string{"-write", "-force", dir}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
}

func TestNothingToMigrate(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	if err := migrate.Run([]string{dir}, &out, &errOut); !errors.Is(err, migrate.ErrNothing) {
		t.Fatalf("no config: %v", err)
	}
	if !strings.Contains(errOut.String(), "no golangci-lint configuration") {
		t.Fatalf("exit 1 without a reason on stderr: %q", errOut.String())
	}
}

func TestMigrateKeepsWarnUnusedAndFlagsAWorkingDirectoryPathBase(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".golangci.yml", "version: \"2\"\nrun:\n  relative-path-mode: wd\nformatters:\n  enable: [gofmt]\n  exclusions:\n    warn-unused: true\n    paths: ['^gen/']\n")
	res, err := migrate.Migrate(migrate.Find(dir))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse([]byte(res.Config))
	if err != nil || !cfg.Exclusions.WarnUnused {
		t.Fatalf("warn-unused lost: %+v %v", cfg, err)
	}
	var unsupported []string
	for _, n := range res.Notes {
		if n.Status == "unsupported" {
			unsupported = append(unsupported, n.Setting)
		}
	}
	if strings.Join(unsupported, ",") != "run.relative-path-mode" {
		t.Errorf("unsupported = %v", unsupported)
	}
}

func TestConfigsWithoutFormattersMigrateToPlainGofmt(t *testing.T) {
	cases := map[string]string{
		"no formatters":   "version: \"2\"\nlinters:\n  enable: [errcheck]\n",
		"photoprism":      "version: \"2\"\nlinters:\n  default: standard\n  enable: [revive, gosec, gocritic, misspell]\n  disable: [funlen, errcheck]\n  settings:\n    misspell:\n      locale: US\n",
		"dive":            "version: \"2\"\nlinters:\n  settings:\n    funlen:\n      lines: 110\n  exclusions:\n    generated: lax\n    paths:\n      - third_party$\nformatters:\n  exclusions:\n    generated: lax\n    paths:\n      - third_party$\n      - builtin$\n",
		"settings only":   "version: \"2\"\nformatters:\n  settings:\n    gofmt:\n      simplify: true\n      rewrite-rules:\n        - pattern: 'interface{}'\n          replacement: 'any'\n",
		"v1 no formatter": "linters:\n  enable: [errcheck]\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, ".golangci.yml", src)
			var out, errOut bytes.Buffer
			if err := migrate.Run([]string{"-write", "-force", dir}, &out, &errOut); err != nil {
				t.Fatalf("got %v, want a migrated config; stderr %q", err, errOut.String())
			}
			cfg, err := config.Load(filepath.Join(dir, config.FileName))
			if err != nil {
				t.Fatal(err)
			}
			g := cfg.Settings.GoFmt
			if !slices.Equal(cfg.Enable, []string{config.GoFmt}) || g.Simplify == nil || *g.Simplify || len(g.RewriteRules) != 0 {
				t.Fatalf("golangci-lint fmt runs go/format alone here, got enable %v simplify %v rules %v", cfg.Enable, g.Simplify, g.RewriteRules)
			}
		})
	}
}

func TestPlainGofmtKeepsTheFormatterExclusions(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".golangci.yml", "version: \"2\"\nformatters:\n  exclusions:\n    generated: strict\n    paths: ['^gen/']\n")
	res, err := migrate.MigrateFmt(migrate.Find(dir))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse([]byte(res.Config))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Exclusions.Generated != config.GeneratedStrict || !slices.Equal(cfg.Exclusions.Paths, []string{"^gen/"}) {
		t.Fatalf("exclusions lost: %+v", cfg.Exclusions)
	}
}

func TestMigrateForRunEnablesNothingWithoutAFormatter(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".golangci.yml", "version: \"2\"\nlinters:\n  enable: [errcheck]\n")
	res, err := migrate.Migrate(migrate.Find(dir))
	if err != nil || res.Config != "" {
		t.Fatalf("golangci-lint run reports no formatter here, got %q %v", res.Config, err)
	}
}

func TestOnlyUnsupportedFormattersExitOneWithAReason(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".golangci.yml", "version: \"2\"\nformatters:\n  enable: [swaggo]\n")
	var out, errOut bytes.Buffer
	if err := migrate.Run([]string{"-format", "json", dir}, &out, &errOut); !errors.Is(err, migrate.ErrNothing) {
		t.Fatalf("got %v, want ErrNothing", err)
	}
	if !strings.Contains(errOut.String(), "swaggo") {
		t.Fatalf("exit 1 without a reason on stderr: %q", errOut.String())
	}
}
