package paritytest

import (
	"strings"
	"testing"
)

func vlintFlag(id string) string { return "-" + strings.ReplaceAll(id, "-", "") }

func TestVlintFlag(t *testing.T) {
	for id, want := range map[string]string{"doc-comment": "-doccomment", "adr-ref": "-adrref", "clock-seam": "-clockseam", "env-root": "-envroot", "layout": "-layout"} {
		if got := vlintFlag(id); got != want {
			t.Errorf("vlintFlag(%q) = %q, want %q", id, got, want)
		}
	}
}
