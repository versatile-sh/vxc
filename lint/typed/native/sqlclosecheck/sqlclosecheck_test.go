package sqlclosecheck_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/sqlclosecheck"
)

func TestDeferOnlyMode(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), sqlclosecheck.Analyzer, "sqlx_examples", "pgx_examples", "defers")
}
