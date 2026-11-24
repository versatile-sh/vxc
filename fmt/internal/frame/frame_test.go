package frame

import (
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x", "f.bin")
	w := NewWriter("T1")
	w.Uint(7)
	w.Int(-9)
	w.Bool(true)
	w.String("héllo")
	w.Bytes([]byte{1, 2, 3})
	if err := w.Save(p); err != nil {
		t.Fatal(err)
	}
	r, err := Load(p, "T1")
	if err != nil {
		t.Fatal(err)
	}
	var b [3]byte
	if r.Uint() != 7 || r.Int() != -9 || !r.Bool() || r.String() != "héllo" {
		t.Fatal("values differ")
	}
	r.Fixed(b[:])
	if r.Err() != nil || b != [3]byte{1, 2, 3} {
		t.Fatalf("err %v bytes %v", r.Err(), b)
	}
}

func TestTruncatedAndWrongMagic(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f.bin")
	w := NewWriter("T1")
	w.String("abcdef")
	if err := w.Save(p); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p, "T2"); err == nil {
		t.Fatal("wrong magic accepted")
	}
	r, _ := Load(p, "T1")
	r.buf = r.buf[:3]
	_ = r.String()
	if r.Err() == nil {
		t.Fatal("truncated string accepted")
	}
}
