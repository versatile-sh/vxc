package modernize

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/analysis/analyzerutil"
)

func TestSuiteDocsMatchUpstreamExtraction(t *testing.T) {
	for _, a := range Suite {
		want := analyzerutil.MustExtractDoc(doc, a.Name)
		if a.Doc != want {
			t.Errorf("%s: Doc differs from analyzerutil.MustExtractDoc", a.Name)
		}
	}
}
