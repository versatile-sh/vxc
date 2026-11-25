package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/rules/layout"
)

const contextConfig = `
rules: {nolint-unused: warn}
options:
  forbid-call: {tests: false}
overrides:
  - files: ["**/internal/**"]
    rules: {doc-comment: off}
  - files: ["cmd/**", "**/main.go"]
    rules: {forbid-call: off, layout: warn}
  - files: ["**/*_test.go"]
    options:
      forbid-call: {tests: true}
  - files: ["a/**"]
    rules: {no-init: warn}
    options:
      layout: {forbidden-folders: [x]}
`

func referenceContext(cfg *rules.Config, chosen []port.SyntaxRule, path string) []byte {
	rel := cfg.Rel(path)
	b := make([]byte, 0, len(chosen)+1)
	for _, r := range chosen {
		b = append(b, byte(cfg.Level(r.Name(), rel)))
	}
	b = append(b, byte(cfg.Level(nolint.Unused, rel)))
	return append(b, optionsBytes(cfg.OptionsFor(rel))...)
}

func TestFileContextEqualsTheReference(t *testing.T) {
	cfg, err := rules.Parse("/w/vxc.yml", []byte(contextConfig))
	if err != nil {
		t.Fatal(err)
	}
	chosen, err := rules.Build(cfg.OptionsFor(""))
	if err != nil {
		t.Fatal(err)
	}
	chosen = append(chosen, layout.Rule{})
	ctx := fileContext(cfg, chosen)
	paths := []string{
		"/w/a/x.go", "/w/a/internal/x.go", "/w/cmd/vxc/main.go", "/w/main.go", "/w/a/x_test.go", "/w/b/x.go", "/w/internal/a/b_test.go",
		"/w/cmd/x_test.go", "/other/a/x.go", "rel/a/x.go", "/w/a/../b/x.go",
	}
	for round := range 2 {
		for _, p := range paths {
			if got, want := ctx(p), referenceContext(cfg, chosen, p); !bytes.Equal(got, want) {
				t.Fatalf("round %d %s: context %q, reference %q", round, p, got, want)
			}
		}
	}
	if got, want := fileContext(nil, chosen)("/w/a/x.go"), referenceContext(nil, chosen, "/w/a/x.go"); !bytes.Equal(got, want) {
		t.Fatalf("nil config: context %q, reference %q", got, want)
	}
}

func BenchmarkFileContext(b *testing.B) {
	cfg, err := rules.Parse("/w/vxc.yml", []byte(contextConfig))
	if err != nil {
		b.Fatal(err)
	}
	chosen, _ := rules.Build(cfg.OptionsFor(""))
	ctx := fileContext(cfg, chosen)
	b.ReportAllocs()
	for b.Loop() {
		ctx("/w/staging/src/k8s.io/apiserver/pkg/endpoints/handlers/negotiation/negotiate.go")
	}
}

func TestFileContextIsTheSameInAnotherProcess(t *testing.T) {
	parse := func() *rules.Config {
		cfg, err := rules.Parse("/w/vxc.yml", []byte(contextConfig))
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	chosen, err := rules.Build(parse().OptionsFor(""))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/w/a/x_test.go", "/w/b/y_test.go", "/w/a/x.go", "/w/cmd/main.go"} {
		if a, b := fileContext(parse(), chosen)(p), fileContext(parse(), chosen)(p); !bytes.Equal(a, b) {
			t.Fatalf("%s: context %q differs from %q between two loads of the same config", p, a, b)
		}
	}
}

func TestFileContextChangesWithTheYear(t *testing.T) {
	keys := map[int]string{}
	for _, y := range []int{2026, 2027} {
		cfg, err := rules.Parse("/w/vxc.yml", []byte(contextConfig))
		if err != nil {
			t.Fatal(err)
		}
		at := func() time.Time { return time.Date(y, 6, 1, 0, 0, 0, 0, time.UTC) }
		Tool{Clock: at}.pinYear(cfg)
		keys[y] = string(fileContext(cfg, nil)("/w/a/x.go"))
	}
	if keys[2026] == keys[2027] {
		t.Fatal("the cache key of a file is the same in two different years")
	}
}
