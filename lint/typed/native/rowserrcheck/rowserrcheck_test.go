package rowserrcheck_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/rowserrcheck"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestDefaultSettingsCheckDatabaseSQL(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), rowserrcheck.Analyzer, "a", "b")
}

func TestPackagesAddRowsTypesToCheck(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), rowserrcheck.New(typedapi.RowserrcheckSettings{Packages: []string{"rowserrcheckpkg/db"}}), "rowserrcheckpkg", "a")
}

func TestConfigureReadsPackagesAndRejectsUnknownKeys(t *testing.T) {
	a, err := rowserrcheck.Configure(map[string]any{"packages": []any{"rowserrcheckpkg/db"}})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "rowserrcheckpkg")
	if _, err := rowserrcheck.Configure(map[string]any{"nope": true}); err == nil {
		t.Fatal("an unknown setting was accepted")
	}
}
