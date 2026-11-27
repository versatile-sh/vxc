package promlinter

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
)

const source = `package m

import "github.com/prometheus/client_golang/prometheus"

var (
	a = prometheus.NewCounter(prometheus.CounterOpts{Name: "requests", Help: "h"})
	b = prometheus.NewCounter(prometheus.CounterOpts{Name: "nohelp_total"})
	c = prometheus.NewCounter(prometheus.CounterOpts{Name: "wait_milliseconds_total", Help: "h"})
	d = prometheus.NewGauge(prometheus.GaugeOpts{Name: "app:size", Help: "h"})
	e = prometheus.NewGauge(prometheus.GaugeOpts{Name: "queueSize", Help: "h"})
	f = prometheus.NewGauge(prometheus.GaugeOpts{Name: "latency_histogram_seconds", Help: "h"})
	g = prometheus.NewGauge(prometheus.GaugeOpts{Name: "queue_count", Help: "h"})
	h = prometheus.NewGauge(prometheus.GaugeOpts{Name: "wait_ms", Help: "h"})
	i = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "vec_total", Help: "h"})
)
`

func findings(t *testing.T, settings map[string]any) []string {
	t.Helper()
	a, err := Configure(settings)
	if err != nil {
		t.Fatalf("Configure(%v): %v", settings, err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "a.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	pass := &analysis.Pass{Fset: fset, Files: []*ast.File{file}, Report: func(d analysis.Diagnostic) { got = append(got, d.Message) }}
	if _, err := a.Run(pass); err != nil {
		t.Fatal(err)
	}
	return got
}

func has(got []string, part string) bool {
	return slices.ContainsFunc(got, func(m string) bool { return strings.Contains(m, part) })
}

func TestConfigureAppliesEverySetting(t *testing.T) {
	base := findings(t, nil)
	for _, part := range []string{
		"counter metrics should", "no help text", "use base unit", "':'", "camelCase",
		"should not include type", "non-histogram", "abbreviated units",
	} {
		if !has(base, part) {
			t.Fatalf("defaults miss %q: %v", part, base)
		}
	}
	if has(base, "at least 2 arguments") {
		t.Fatalf("defaults report a strict-only finding: %v", base)
	}
	if got := findings(t, map[string]any{"strict": true}); !has(got, "at least 2 arguments") {
		t.Errorf("strict: missing the argument-count finding: %v", got)
	}
	if got := findings(t, map[string]any{"strict": "true"}); !has(got, "at least 2 arguments") {
		t.Errorf("strict as a string: missing the argument-count finding: %v", got)
	}
	cases := map[string]string{
		"Help":                     "no help text",
		"MetricUnits":              "use base unit",
		"Counter":                  "counter metrics should",
		"HistogramSummaryReserved": "non-histogram",
		"MetricTypeInName":         "should not include type",
		"ReservedChars":            "':'",
		"CamelCase":                "camelCase",
		"lintUnitAbbreviations":    "abbreviated units",
	}
	for name, part := range cases {
		got := findings(t, map[string]any{"disabled-linters": []any{name}})
		if has(got, part) {
			t.Errorf("disabled-linters %s still reports %q: %v", name, part, got)
		}
		if len(got) == 0 || len(got) >= len(base) {
			t.Errorf("disabled-linters %s: %d findings, defaults %d", name, len(got), len(base))
		}
	}
	if got := findings(t, map[string]any{"disabled-linters": []any{"Bogus"}}); len(got) != len(base) {
		t.Errorf("an unknown disabled linter changed the findings: %v", got)
	}
}

func TestConfigureRefusesUnknownKeys(t *testing.T) {
	if _, err := Configure(map[string]any{"nope": true}); err == nil {
		t.Fatal("an unknown key was accepted")
	}
}
