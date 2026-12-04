package gor

import "testing"

type helper struct{ t *testing.T }

func (h helper) fail() { h.t.FailNow() }

func TestGo(t *testing.T) {
	go func() {
		t.Fatal("a")
		t.Skip()
		t.Error("fine")
	}()
	go t.FailNow()
	go t.Skipf("x")
	go helper{t}.fail()
	f := func() { t.Fatalf("closure") }
	go f()
	go named(t)
	var b testing.TB = t
	go func() { b.Fatal("iface") }()
	go func() { go func() { t.SkipNow() }() }()
}

func named(t *testing.T) { t.Fatal() }

func BenchmarkGo(b *testing.B) {
	go func() { b.Fatal("b") }()
	for i := 0; i < b.N; i++ {
		go func() { b.FailNow() }()
	}
}

func Generic[T *testing.T](t T) {
	go func() { _ = t }()
}
