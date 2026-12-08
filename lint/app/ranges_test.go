package app_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMultiLineFindingsMatchGolangciLint(t *testing.T) {
	for _, linter := range []string{"dupl", "gosec", "revive"} {
		t.Run(linter, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", "ranges", linter+".peer"))
			if err != nil {
				t.Fatal(err)
			}
			if got := reportsOf(t, filepath.Join("testdata", "ranges", linter), nil, ""); got != string(want) {
				t.Errorf("stdout and reports differ from golangci-lint 2.15.0's\ngot:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
