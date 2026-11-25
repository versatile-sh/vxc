package align_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/internal/align"
	"github.com/versatile-sh/vxc/fmt/internal/align/aligntest"
)

func TestAlignerCases(t *testing.T) {
	var a align.Aligner
	for _, in := range []string{
		"", "a", "a\n", "\n\n", "\ta\n\t\tb\n", "a\tb\nccc\td\n", "a\vb\nccc\vd\n\fx\ty\n",
		"x\t\xff/* c */\xff\n", "s := \xff\"é\"\xff\t// c\n", "a \t\n", "\xff\xff \n", "\xffopen",
		"k:\vv,\nkey:\vvalue,\n\n", "\t\v\n\t\v\n", "a\t\tb\n\t\tc\n", "é\tx\nab\ty\n",
		"\xff\n\t\xff\tz\n", "a\t", "a\tb\t", "  lead\n", "x  \xff\xff  \n",
	} {
		Check(t, &a, []byte(in), "case")
	}
}

func FuzzAligner(f *testing.F) {
	for _, s := range []string{"a\tb\nccc\td\n", "\ta\vb\n\fé\xff\t\n\xff x\n", "k:\vv,\n\tkey:\vvalue,\n"} {
		f.Add([]byte(s))
	}
	alphabet := []byte{'a', 'b', ' ', '\t', '\v', '\n', '\f', align.Escape, 0xc3, 0xa9, '/'}
	var a align.Aligner
	f.Fuzz(func(t *testing.T, raw []byte) {
		in := make([]byte, len(raw))
		for i, b := range raw {
			in[i] = alphabet[int(b)%len(alphabet)]
		}
		Check(t, &a, in, "fuzz")
	})
}

func Check(t *testing.T, a *align.Aligner, in []byte, name string) {
	t.Helper()
	want := aligntest.Reference(in)
	if got := a.Append(nil, in); !bytes.Equal(got, want) {
		t.Fatalf("%s: aligner differs from tabwriter+trimmer for %q:\n%s", name, in, diff(want, got))
	}
	if got := a.Append([]byte("prefix"), in); !bytes.Equal(got, append([]byte("prefix"), want...)) {
		t.Fatalf("%s: Append does not append for %q", name, in)
	}
	if !a.Matches(in, want) {
		t.Fatalf("%s: Matches rejects its own output for %q", name, in)
	}
	for _, cut := range []int{len(want) - 1, len(want) / 2} {
		if cut >= 0 && cut < len(want) && a.Matches(in, want[:cut]) {
			t.Fatalf("%s: Matches accepts a truncated want for %q", name, in)
		}
	}
	if len(want) > 0 {
		if a.Matches(in, append(bytes.Clone(want), 'x')) {
			t.Fatalf("%s: Matches accepts a longer want for %q", name, in)
		}
		flip := bytes.Clone(want)
		flip[len(flip)/2] ^= 1
		if a.Matches(in, flip) {
			t.Fatalf("%s: Matches accepts a changed want for %q", name, in)
		}
	}
}

func diff(want, got []byte) string {
	i := 0
	for i < len(want) && i < len(got) && want[i] == got[i] {
		i++
	}
	lo := max(0, i-40)
	return "want: " + strings.ReplaceAll(string(want[lo:min(len(want), i+40)]), "\t", "→") + "\ngot:  " + strings.ReplaceAll(string(got[lo:min(len(got), i+40)]), "\t", "→")
}
