//go:build parity

package typed_test

import (
	"os"
	"testing"
)

func TestKitLoadMatchesGoListOnTheParityCorpus(t *testing.T) {
	dir := os.Getenv("VX_PARITY_DIR")
	if dir == "" {
		t.Fatal("set VX_PARITY_DIR to a Go module checkout")
	}
	compareLoaders(t, dir)
}
