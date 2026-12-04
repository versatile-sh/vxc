package tests

import "testing"

func TestLib(t *testing.T) {
	f := fixture{name: "x"}
	sink = onlyInTests()
	_ = f
}

func helperNeverCalled(t *testing.T) {}

func BenchmarkLib(b *testing.B) {
	for b.Loop() {
		sink = onlyInTests()
	}
}
