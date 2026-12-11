package b

import "testing"

func TestTriple(t *testing.T) {
	if got := Triple(2); got != 6 {
		t.Fatalf("Triple(2) = %d, want 6", got)
	}
}
