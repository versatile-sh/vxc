package testifylint

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	var b bool
	var got []int
	expected := 1
	assert.Equal(t, true, b)       // want "bool-compare: use assert.True"
	assert.Equal(t, 1, len(got))   // want "len: use assert.Len"
	assert.Equal(t, got, expected) // want "expected-actual: need to reverse actual and expected values"
}
