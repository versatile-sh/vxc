package configdiff

import "testing"

func TestNormalizeMakesPathsRelativeAndDiffMatchesDuplicates(t *testing.T) {
	root := "/corpus/cobra"
	a := Normalize(root, "/corpus/cobra/cmd/x.go", 7, "  line is   too\tlong ", "lll")
	b := Normalize(root, "cmd/x.go", 7, "line is too long", "max-line-length")
	if a.Key != "cmd/x.go:7: line is too long" || a.Key != b.Key {
		t.Fatalf("keys %q %q, want the same relative form", a.Key, b.Key)
	}
	left := []Issue{a, a, {Key: "only-left"}}
	right := []Issue{b, {Key: "only-right"}}
	onlyLeft, onlyRight := Diff(left, right)
	if len(onlyLeft) != 2 || onlyLeft[0].Key != a.Key || onlyLeft[1].Key != "only-left" {
		t.Fatalf("onlyLeft = %+v", onlyLeft)
	}
	if len(onlyRight) != 1 || onlyRight[0].Key != "only-right" {
		t.Fatalf("onlyRight = %+v", onlyRight)
	}
}

func TestNormalizeMatchesUnusedNolintAcrossLinters(t *testing.T) {
	root := "/corpus/yay"
	g := Normalize(root, "/corpus/yay/command_test.go", 2929, "directive `//nolint:staticcheck // x` is unused for linter \"staticcheck\"", "nolintlint")
	v := Normalize(root, "command_test.go", 2929, "//nolint directive for staticcheck suppresses nothing", "nolint-unused")
	if g.Key != v.Key {
		t.Fatalf("keys %q %q, want one key for the same unused directive", g.Key, v.Key)
	}
	other := Normalize(root, "command_test.go", 2929, "unused parameter", "revive")
	if other.Key == g.Key {
		t.Fatalf("key %q collapses a non-nolint finding", other.Key)
	}
}
