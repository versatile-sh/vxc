package lit

import "testing"

func TestMain(m *testing.M) {
	go m.Run()
}

func TestOther(t *testing.T) {}
