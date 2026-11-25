package m

import "testing"

func TestF(t *testing.T) {
	_, _, _, _ = four()
}

func helper() {
	_, _, _, _ = four()
}
