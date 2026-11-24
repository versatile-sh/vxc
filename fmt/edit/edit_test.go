package edit_test

import (
	"bytes"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/edit"
)

func TestApplyOfLinesRebuildsTheOutput(t *testing.T) {
	cases := [][2]string{
		{"a\nb\nc\n", "a\nB\nc\n"},
		{"a\nb\nc\n", "a\nc\n"},
		{"a\nc\n", "a\nb\nc\n"},
		{"", "x\n"},
		{"x\n", ""},
		{"a\nb", "a\nb\n"},
		{"1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n", "0\n1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n"},
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		var a, b []string
		for range r.IntN(30) {
			a = append(a, string(rune('a'+r.IntN(5))))
		}
		for _, l := range a {
			if r.IntN(4) > 0 {
				b = append(b, l)
			}
			if r.IntN(5) == 0 {
				b = append(b, "new")
			}
		}
		cases = append(cases, [2]string{join(a), join(b)})
	}
	for _, c := range cases {
		got := edit.Apply([]byte(c[0]), edit.Lines([]byte(c[0]), []byte(c[1])))
		if !bytes.Equal(got, []byte(c[1])) {
			t.Fatalf("%q -> %q: got %q", c[0], c[1], got)
		}
	}
}

func join(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func TestWithinKeepsOnlyTheTouchedLines(t *testing.T) {
	old := []byte("a\nx\nb\nc\nd\ne\nf\ng\nh\ny\ni\n")
	new := []byte("a\nX\nb\nc\nd\ne\nf\ng\nh\nY\ni\n")
	es := edit.Lines(old, new)
	if len(es) != 2 {
		t.Fatalf("edits %v", es)
	}
	got := edit.Apply(old, edit.Within(es, 0, 3))
	if string(got) != "a\nX\nb\nc\nd\ne\nf\ng\nh\ny\ni\n" {
		t.Fatalf("got %q", got)
	}
}

func TestAdjacentChangesOfEqualSizeAreOneEditPerLine(t *testing.T) {
	es := edit.Lines([]byte("a\nb\nc\n"), []byte("A\nB\nC\n"))
	if len(es) != 3 {
		t.Fatalf("edits %v", es)
	}
	if got := edit.Apply([]byte("a\nb\nc\n"), edit.Within(es, 1, 1)); string(got) != "a\nB\nc\n" {
		t.Fatalf("got %q", got)
	}
}
