package spancheck_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/spancheck"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

var allChecks = []string{"end", "record-error", "set-status"}

func TestDefaultSettingsCheckEnd(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), spancheck.Analyzer, "base")
}

func TestIgnoreCheckSignaturesSkipTheErrorChecks(t *testing.T) {
	a := spancheck.New(typedapi.SpancheckSettings{Checks: allChecks, IgnoreCheckSignatures: []string{"telemetry.Record", "recordErr"}})
	analysistest.Run(t, analysistest.TestData(), a, "disableerrorchecks")
}

func TestExtraStartSpanSignaturesAddStarters(t *testing.T) {
	a := spancheck.New(typedapi.SpancheckSettings{Checks: allChecks, ExtraStartSpanSignatures: []string{"util.TestStartTrace:opentelemetry", "enableall.testStartTrace:opencensus"}})
	analysistest.Run(t, analysistest.TestData(), a, "enableall")
}

func TestConfigureReadsEveryKeyAndRejectsUnknownKeys(t *testing.T) {
	a, err := spancheck.Configure(map[string]any{
		"checks":                      []any{"end", "record-error", "set-status"},
		"extra-start-span-signatures": []any{"util.TestStartTrace:opentelemetry", "enableall.testStartTrace:opencensus"},
	})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "enableall")
	b, err := spancheck.Configure(map[string]any{"checks": []any{"end", "record-error", "set-status"}, "ignore-check-signatures": []any{"telemetry.Record", "recordErr"}})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), b, "disableerrorchecks")
	if _, err := spancheck.Configure(map[string]any{"nope": true}); err == nil {
		t.Fatal("an unknown setting was accepted")
	}
}
