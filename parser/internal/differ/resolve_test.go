package differ

import "testing"

func TestResolutionMatchesGoParserOnASample(t *testing.T) {
	var d Differ
	n := 0
	for path, src := range stdFiles(t, "go", "cmd/compile/internal/syntax", "internal/types/testdata/check", "strings", "net/http") {
		n++
		if class, diff := d.CompareResolution(path, src); !class.Explained() {
			t.Errorf("%s: %s: %s", path, class, diff)
		}
	}
	if n < 100 {
		t.Fatalf("only %d files", n)
	}
}
