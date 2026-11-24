package forbidcall

import "testing"

func BenchmarkForbidden(b *testing.B) {
	patterns := defaults().patterns
	var buf []byte
	names := [][]byte{[]byte("Sprintf"), []byte("Split"), []byte("Errorf"), []byte("Join")}
	b.ReportAllocs()
	for b.Loop() {
		for _, n := range names {
			forbidden(&buf, patterns, "strings", n)
		}
	}
}
