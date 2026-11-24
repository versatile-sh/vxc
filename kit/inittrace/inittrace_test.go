package inittrace

import "testing"

func TestParseSumsEveryInitLine(t *testing.T) {
	trace := "init internal/bytealg @0.008 ms, 0 ms clock, 0 bytes, 0 allocs\n" +
		"init example.com/a @1.5 ms, 0.25 ms clock, 45056 bytes, 1536 allocs\n" +
		"some other output\n" +
		"init example.com/b @1.7 ms, 0.01 ms clock, 64 bytes, 2 allocs\n"
	got, err := Parse([]byte(trace))
	if err != nil || got != (Work{Allocs: 1538, Bytes: 45120}) {
		t.Fatalf("Parse = %+v, %v", got, err)
	}
}
