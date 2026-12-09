package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAVetPositionMovesToItsColumnInTheCoverInstrumentedFile(t *testing.T) {
	dir := t.TempDir()
	srcLine := "func V() { fmt.Printf(\"%d\\n\", \"x\") }"
	covLine := "func V() {goCover_x_0[0] = 1 ; goCover_x_0[1] = 1; fmt.Printf(\"%d\\n\", \"x\") }"
	src, cov := filepath.Join(dir, "v.go"), filepath.Join(dir, "v.cover.go")
	head := "package v\n\nimport \"fmt\"\n\n"
	if err := os.WriteFile(src, []byte(head+srcLine+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cov, []byte("//line "+src+":1:1\n"+head+covLine+"\n\nvar goCover_x_0 [2]uint32\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := newColumnMap(src, cov)
	cases := []struct{ from, want int }{
		{strings.Index(srcLine, "%d") + 1, strings.Index(covLine, "%d") + 1},
		{strings.Index(srcLine, "fmt") + 1, strings.Index(covLine, "fmt") + 1},
		{1, 1},
	}
	for _, c := range cases {
		if line, col, ok := m.at(5, c.from); !ok || line != 5 || col != c.want {
			t.Errorf("column %d: got %d:%d %v, want 5:%d", c.from, line, col, ok, c.want)
		}
	}
}
