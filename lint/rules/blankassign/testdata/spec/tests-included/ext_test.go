package m_test

import (
	"testing"

	m "example.com/m"
)

func TestExternal(t *testing.T) {
	_, _, _, _ = 1, 2, 3, 4
	m.F()
}
