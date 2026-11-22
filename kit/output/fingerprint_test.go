package output_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/output"
)

func TestLineHashesMatchCodeqlAction(t *testing.T) {
	inputs, err := filepath.Glob(filepath.Join("testdata", "linehash", "*.txt"))
	if err != nil || len(inputs) == 0 {
		t.Fatalf("no inputs: %v", err)
	}
	for _, in := range inputs {
		src, err := os.ReadFile(in)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(strings.TrimSuffix(in, ".txt") + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var want []string
		if err := json.Unmarshal(raw, &want); err != nil {
			t.Fatal(err)
		}
		if got := output.LineHashes(src); !slices.Equal(got, want) {
			t.Errorf("%s:\n got %v\nwant %v", in, got, want)
		}
	}
}
