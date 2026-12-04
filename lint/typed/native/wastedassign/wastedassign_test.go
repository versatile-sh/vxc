package wastedassign_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native/wastedassign"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestTheAnalyzerReportsOnTheUpstreamTestData(t *testing.T) {
	analysistest.Run(t, filepath.Join(upstreamDir(t), "testdata"), wastedassign.Analyzer, "a")
}

func upstreamDir(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-json", "github.com/sanposhiho/wastedassign/v2").Output()
	if err != nil {
		t.Fatal(err)
	}
	var mod struct {
		Dir string
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		t.Fatal(err)
	}
	if mod.Dir == "" {
		t.Fatal("github.com/sanposhiho/wastedassign/v2 has no dir")
	}
	return mod.Dir
}
