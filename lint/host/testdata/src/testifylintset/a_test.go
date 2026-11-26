package testifylintset

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	var b bool
	var got []int
	expected := 1
	assert.Equal(t, true, b)
	assert.Equal(t, 1, len(got))
	assert.Equal(t, got, expected) // want "expected-actual: need to reverse actual and expected values"
}
