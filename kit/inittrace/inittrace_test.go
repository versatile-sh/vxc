package inittrace

import (
	"slices"
	"testing"
)

func TestParseSumsEveryInitLine(t *testing.T) {
	trace := "init internal/bytealg @0.008 ms, 0 ms clock, 0 bytes, 0 allocs\n" +
		"init example.com/a @1.5 ms, 0.25 ms clock, 45056 bytes, 1536 allocs\n" +
		"some other output\n" +
		"init example.com/b @1.7 ms, 0.01 ms clock, 64 bytes, 2 allocs\n"
	got, err := Parse([]byte(trace))
	if err != nil || got.Allocs != 1538 || got.Bytes != 45120 || len(got.Inits) != 3 {
		t.Fatalf("Parse = %+v, %v", got, err)
	}
}

func TestHeaviestNamesThePackagesThatAllocatedMost(t *testing.T) {
	trace := "init example.com/small @0.1 ms, 0 ms clock, 64 bytes, 2 allocs\n" +
		"init example.com/big @1.5 ms, 0.25 ms clock, 45056 bytes, 1536 allocs\n" +
		"init example.com/none @1.6 ms, 0 ms clock, 0 bytes, 0 allocs\n"
	w, err := Parse([]byte(trace))
	if err != nil {
		t.Fatal(err)
	}
	got := w.Heaviest(2)
	want := []Init{{Package: "example.com/big", Allocs: 1536, Bytes: 45056}, {Package: "example.com/small", Allocs: 2, Bytes: 64}}
	if !slices.Equal(got, want) {
		t.Fatalf("Heaviest(2) = %+v, want %+v", got, want)
	}
	if n := len(w.Heaviest(10)); n != 3 {
		t.Fatalf("Heaviest(10) kept %d inits, want 3", n)
	}
}
