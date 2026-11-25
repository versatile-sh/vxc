package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTablesReadKeyedAndPositionalCases(t *testing.T) {
	src := "package p\n\nconst base = \"a: 1\\n\"\n\nvar keyed = []struct{ name, in, out string }{\n\t{name: \"k\", in: \"x\" + \"y\", out: \"z\"},\n}\n\nvar positional = []T{\n\t{\"p\", base, \"in\", \"out\"},\n}\n"
	path := filepath.Join(t.TempDir(), "t.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := tables(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []table{{name: "k", in: "xy", out: "z"}, {name: "p", config: "a: 1\n", in: "in", out: "out"}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestGofumptConfigMapsEveryFlagOrRefusesTheCase(t *testing.T) {
	cfg, targets, ok := gofumptConfig([]string{"-extra=group_params,clothe_returns", "-lang=go1.13", "foo.go"})
	if !ok || len(targets) != 1 || targets[0] != "foo.go" {
		t.Fatalf("targets %v ok %v", targets, ok)
	}
	for _, line := range []string{"lang-version: \"go1.13\"", "group-params: true", "clothe-returns: true"} {
		if !strings.Contains(cfg, line) {
			t.Errorf("config lacks %q:\n%s", line, cfg)
		}
	}
	if _, _, ok := gofumptConfig([]string{"-r", "foo", "foo.go"}); ok {
		t.Error("an unmapped flag must drop the case")
	}
}

func TestGofmtConfigReadsSimplifyAndRewriteRules(t *testing.T) {
	cfg, skip := gofmtConfig("-s -r=a->b")
	if skip != "" || !strings.Contains(cfg, "simplify: true") || !strings.Contains(cfg, `pattern: "a"`) || !strings.Contains(cfg, `replacement: "b"`) {
		t.Fatalf("skip %q config:\n%s", skip, cfg)
	}
	if _, skip := gofmtConfig("-x"); skip == "" {
		t.Error("an unknown flag must drop the case")
	}
}

func TestReportFailsOnADifferenceNotListed(t *testing.T) {
	bad := []result{{kase: kase{peer: "gofmt", id: "x", want: []byte("b")}, got: []byte("a")}}
	if report(bad, map[string]string{}, false) != 1 {
		t.Fatal("an unlisted difference must fail")
	}
	if report(bad, map[string]string{"golden/gofmt/x": "why"}, false) != 0 {
		t.Fatal("a listed difference must pass")
	}
}
