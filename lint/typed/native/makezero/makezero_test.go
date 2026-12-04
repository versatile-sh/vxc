package makezero_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/makezero"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestDefaultSettingsReportAppends(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), makezero.Analyzer, "append")
}

func TestAlwaysReportsEveryNonZeroLength(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), makezero.New(typedapi.MakezeroSettings{Always: true}), "always")
}

func TestConfigureReadsAlwaysAndRejectsUnknownKeys(t *testing.T) {
	a, err := makezero.Configure(map[string]any{"always": true})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "always")
	if _, err := makezero.Configure(map[string]any{"nope": true}); err == nil {
		t.Fatal("an unknown setting was accepted")
	}
}
