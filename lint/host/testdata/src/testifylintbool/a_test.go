package testifylint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type flag bool

func cases(t *testing.T, b bool, f flag, n int, p *int) {
	assert.Equal(t, true, b)           // want "bool-compare: use assert.True"
	assert.Equal(t, false, b)          // want "bool-compare: use assert.False"
	assert.EqualValues(t, true, b)     // want "bool-compare: use assert.True"
	assert.Exactly(t, false, b)        // want "bool-compare: use assert.False"
	assert.Equal(t, b, true)           // want "bool-compare: use assert.True"
	assert.Equal(t, b, false)          // want "bool-compare: use assert.False"
	assert.NotEqual(t, true, b)        // want "bool-compare: use assert.False"
	assert.NotEqualValues(t, false, b) // want "bool-compare: use assert.True"
	assert.NotEqual(t, b, true)        // want "bool-compare: use assert.False"
	assert.Equal(t, true, f)           // want "bool-compare: use assert.True"
	assert.Equal(t, false, f)          // want "bool-compare: use assert.False"
	assert.Exactly(t, true, n)
	assert.Equal(t, true, n)                  // want "bool-compare: use assert.True"
	assert.Equal(t, false, p)                 // want "bool-compare: use assert.False"
	assert.Equal(t, true, b, "message %d", n) // want "bool-compare: use assert.True"
	require.Equal(t, false, b)                // want "bool-compare: use require.False"
	require.NotEqual(t, false, b)             // want "bool-compare: use require.True"
	assert.True(t, b == true)                 // want "bool-compare: need to simplify the assertion"
	assert.True(t, b == false)                // want "bool-compare: use assert.False"
	assert.True(t, b != false)                // want "bool-compare: need to simplify the assertion"
	assert.True(t, b != true)                 // want "bool-compare: use assert.False"
	assert.True(t, !b)                        // want "bool-compare: use assert.False"
	assert.False(t, b == true)                // want "bool-compare: need to simplify the assertion"
	assert.False(t, b != true)                // want "bool-compare: use assert.True"
	assert.False(t, !b)                       // want "bool-compare: use assert.True"
	assert.True(t, f == true)                 // want "bool-compare: need to simplify the assertion"
	assert.False(t, f != true)                // want "bool-compare: use assert.True"
	assert.True(t, n == 1)
	assert.True(t, true == b)   // want "bool-compare: need to simplify the assertion"
	assert.False(t, false == b) // want "bool-compare: use assert.True"
	assert.True(t, b)
	assert.False(t, b)
	assert.True(t, b == true, "message") // want "bool-compare: need to simplify the assertion"
}
