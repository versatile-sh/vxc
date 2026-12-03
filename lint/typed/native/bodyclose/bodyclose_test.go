package bodyclose_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/bodyclose"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestDefaultSettingsCheckOnlyClosing(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), bodyclose.Analyzer, "a", "handledresponse")
}

func TestCheckConsumptionIsPerAnalyzer(t *testing.T) {
	consuming := bodyclose.New(typedapi.BodycloseSettings{CheckConsumption: true})
	analysistest.Run(t, analysistest.TestData(), consuming, "consumption")
	analysistest.Run(t, analysistest.TestData(), bodyclose.Analyzer, "a")
	analysistest.Run(t, analysistest.TestData(), consuming, "consumption")
}

func TestConfigureReadsCheckConsumptionAndRejectsUnknownKeys(t *testing.T) {
	a, err := bodyclose.Configure(map[string]any{"check-consumption": true})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "consumption")
	if _, err := bodyclose.Configure(map[string]any{"nope": true}); err == nil {
		t.Fatal("an unknown setting was accepted")
	}
}
