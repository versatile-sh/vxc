package resultcache

import (
	"slices"
	"testing"
)

func TestNormalizeSortsByOperationAndNameAndDropsDuplicates(t *testing.T) {
	got := Normalize([]Input{{Op: "stat", Name: "b"}, {Op: "open", Name: "b"}, {Op: "open", Name: "a"}, {Op: "open", Name: "b"}})
	want := []Input{{Op: "open", Name: "a"}, {Op: "open", Name: "b"}, {Op: "stat", Name: "b"}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestTracedKeyIsItsOwnStableKeySpace(t *testing.T) {
	k, again := sum("k"), sum("k")
	if TracedKey(k) == k || TracedKey(k) == TreeKey(k, "") || TracedKey(k) != TracedKey(again) {
		t.Fatal("traced key must be distinct from the source and tree keys and stable")
	}
}
