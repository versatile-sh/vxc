package scan

import (
	"encoding/binary"
	"math/rand/v2"
	"testing"
)

func runRef(b []byte, in *[256]bool) int {
	for i, c := range b {
		if !in[c] {
			return i
		}
	}
	return len(b)
}

func TestRuns(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	alphabet := []byte("aZz_09 \t\r\n.!@[`{\x00\x7f\x80\xdf\xe1\xff\x10\x19/")
	var b [8]byte
	for i := range 2000000 {
		for j := range b {
			if i < 256*8 {
				b[j] = byte(i/8 + j*31)
			} else {
				b[j] = alphabet[r.IntN(len(alphabet))]
			}
		}
		w := binary.LittleEndian.Uint64(b[:])
		if got, want := idRun(w), runRef(b[:], &idCont); got != want {
			t.Fatalf("idRun(%q) = %d, want %d", b, got, want)
		}
		if got, want := wsRun(w, true), runRef(b[:], &wsSemi); got != want {
			t.Fatalf("wsRun(%q, semi) = %d, want %d", b, got, want)
		}
		if got, want := wsRun(w, false), runRef(b[:], &wsAny); got != want {
			t.Fatalf("wsRun(%q) = %d, want %d", b, got, want)
		}
	}
}
