package closure

import (
	"os"
	"testing"
)

var _ = func() int {
	if false {
		os.Exit(1)
	}
	return 0
}()

func TestMain(m *testing.M) {
	func() {
		m.Run()
	}()
}
