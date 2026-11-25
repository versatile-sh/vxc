package runs

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	code := m.Run()
	if code != 0 {
		println(code)
	}
	exit := os.Exit
	exit(code)
}
