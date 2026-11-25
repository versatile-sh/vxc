package migrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuleguardPlaceholdersResolveAgainstTheConfigFile(t *testing.T) {
	for _, c := range []struct{ mode, base string }{{"", "cfg"}, {"cfg", "cfg"}, {"gomod", "mod"}} {
		t.Run(c.base+c.mode, func(t *testing.T) {
			mod := t.TempDir()
			cfg := filepath.Join(mod, ".config", "lint")
			if err := os.MkdirAll(cfg, 0o750); err != nil {
				t.Fatal(err)
			}
			run := ""
			if c.mode != "" {
				run = "run:\n  relative-path-mode: " + c.mode + "\n"
			}
			yml := "version: \"2\"\n" + run + "linters:\n  default: none\n  enable: [gocritic]\n  settings:\n    gocritic:\n      enabled-checks: [ruleguard]\n      settings:\n        ruleguard:\n          rules: '${config-path}/a.go,${base-path}/b.go'\n"
			if err := os.WriteFile(filepath.Join(cfg, ".golangci.yml"), []byte(yml), 0o600); err != nil {
				t.Fatal(err)
			}
			res, ok, err := Golangci(mod, mod)
			if err != nil || !ok {
				t.Fatalf("Golangci: ok=%v err=%v", ok, err)
			}
			base := map[string]string{"cfg": cfg, "mod": mod}[c.base]
			want := "rules: " + filepath.ToSlash(cfg) + "/a.go," + filepath.ToSlash(base) + "/b.go"
			if !strings.Contains(res.Config, want) {
				t.Fatalf("config lacks %q:\n%s", want, res.Config)
			}
			if u := res.Uncovered(); len(u) != 0 {
				t.Errorf("uncovered = %v", u)
			}
		})
	}
}
