package typed

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestEntryCodecRoundTripsAndRejectsTruncation(t *testing.T) {
	e := entry{Out: [32]byte{1, 2, 3}, DepErrors: true, Facts: true, Findings: []finding{
		{File: "/m/a.go", Line: 3, Col: 7, Offset: 41, Rule: "printf", Message: "bad %d", Pkg: "m"},
		{File: "/m/é.go", Line: 1 << 20, Rule: "SA1000"},
	}}
	raw, err := e.encode()
	if err != nil {
		t.Fatal(err)
	}
	got, ok := decodeEntry(raw)
	if !ok || !reflect.DeepEqual(got, e) {
		t.Fatalf("decoded %+v, %v; want %+v", got, ok, e)
	}
	for i := range raw {
		if _, ok := decodeEntry(raw[:i]); ok {
			t.Fatalf("a %d-byte prefix of a %d-byte entry decoded", i, len(raw))
		}
	}
}

func TestFactSetCodecRoundTrips(t *testing.T) {
	s := factSet{Heads: []factHead{{"printf", "F", "*printf.isWrapper"}, {"ctrlflow", "", "*ctrlflow.noReturn"}}, Stream: []byte{9, 8, 7}}
	raw, err := s.encode()
	if err != nil {
		t.Fatal(err)
	}
	got, ok := decodeFactSet(raw)
	if !ok || !reflect.DeepEqual(got, s) {
		t.Fatalf("decoded %+v, %v; want %+v", got, ok, s)
	}
}

func TestCodecDecodersNeverPanicOnGarbage(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		b := make([]byte, r.IntN(80))
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		decodeEntry(b)
		decodeFactSet(b)
	}
}

func TestEntryCodecRefusesWhatItCannotRoundTrip(t *testing.T) {
	if _, err := (entry{Findings: []finding{{Line: -1}}}).encode(); err == nil {
		t.Fatal("a negative line encoded")
	}
}
