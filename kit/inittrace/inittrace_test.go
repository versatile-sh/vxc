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

func TestParseOutsideStdIgnoresTheStandardLibraryWhoseInitVaries(t *testing.T) {
	trace := "init go/types @1 ms, 0.1 ms clock, 100 bytes, 145 allocs\n" +
		"init go/types @1 ms, 0.1 ms clock, 100 bytes, 147 allocs\n" +
		"init internal/bytealg @0.008 ms, 0 ms clock, 0 bytes, 0 allocs\n" +
		"init github.com/versatile-sh/vxc/kit/load @1.5 ms, 0.25 ms clock, 4096 bytes, 30 allocs\n" +
		"init golang.org/x/sys/unix @1.6 ms, 0.1 ms clock, 64 bytes, 2 allocs\n" +
		"init main @1.7 ms, 0.01 ms clock, 32 bytes, 1 allocs\n"
	got, err := ParseOutsideStd([]byte(trace))
	if err != nil || got != (Work{Allocs: 33, Bytes: 4192}) {
		t.Fatalf("ParseOutsideStd = %+v, %v", got, err)
	}
	for _, std := range []string{"145", "147"} {
		varying := "init go/types @1 ms, 0.1 ms clock, 100 bytes, " + std + " allocs\n" + trace[len("init go/types @1 ms, 0.1 ms clock, 100 bytes, 145 allocs\ninit go/types @1 ms, 0.1 ms clock, 100 bytes, 147 allocs\n"):]
		if again, _ := ParseOutsideStd([]byte(varying)); again != got {
			t.Fatalf("the standard library moved the count: %+v, want %+v", again, got)
		}
	}
}
