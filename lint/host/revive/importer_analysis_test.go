package revive

import (
	"errors"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host/revive/internal/revive/lint"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

type brokenImporter struct{}

func (brokenImporter) Import(string) (*types.Package, error) { return nil, errors.New("broken") }

func (brokenImporter) ImportFrom(string, string, types.ImportMode) (*types.Package, error) {
	return nil, errors.New("broken")
}

func TestTimeNamingFiresWhenRevivesOwnImporterCannotResolveTheStandardLibrary(t *testing.T) {
	defer lint.UseDefaultImporter(brokenImporter{})()
	a, err := Linter(typedapi.ReviveSettings{Rules: []typedapi.ReviveRule{{Name: "time-naming"}}})
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.Abs(filepath.Join("..", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, a, "revivetimenaming")
}
