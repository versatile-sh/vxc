package adrref_test

import (
	"os"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/rules/adrref"
)

func TestProtoCommentsReportsCommentsAndNotStrings(t *testing.T) {
	src, err := os.ReadFile("testdata/scan.proto")
	if err != nil {
		t.Fatal(err)
	}
	want := []adrref.Position{{Line: 1, Col: 1}, {Line: 3, Col: 1}}
	if got := adrref.ProtoComments(src); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
