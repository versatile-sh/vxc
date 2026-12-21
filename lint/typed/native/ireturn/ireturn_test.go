package ireturn_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/typed/native/ireturn"
)

func TestNolintDirectiveIsLeftToTheNolintProcessor(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), ireturn.Analyzer, "nolint")
}
