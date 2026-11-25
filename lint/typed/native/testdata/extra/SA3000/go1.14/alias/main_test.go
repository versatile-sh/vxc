package alias

import "testing"

type M = testing.M

func TestMain(m *M) {
	m.Run()
}
