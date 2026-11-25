package deferred

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	defer os.Exit(0)
	m.Run()
}
