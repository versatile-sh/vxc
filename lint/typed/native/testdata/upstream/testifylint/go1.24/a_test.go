package testifylint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type flag bool

func cases(t *testing.T, b bool, f flag, n int, p *int) {
	assert.Equal(t, true, b)           //@ diag("bool-compare: use assert.True")
	assert.Equal(t, false, b)          //@ diag("bool-compare: use assert.False")
	assert.EqualValues(t, true, b)     //@ diag("bool-compare: use assert.True")
	assert.Exactly(t, false, b)        //@ diag("bool-compare: use assert.False")
	assert.Equal(t, b, true)           //@ diag("bool-compare: use assert.True")
	assert.Equal(t, b, false)          //@ diag("bool-compare: use assert.False")
	assert.NotEqual(t, true, b)        //@ diag("bool-compare: use assert.False")
	assert.NotEqualValues(t, false, b) //@ diag("bool-compare: use assert.True")
	assert.NotEqual(t, b, true)        //@ diag("bool-compare: use assert.False")
	assert.Equal(t, true, f)           //@ diag("bool-compare: use assert.True")
	assert.Equal(t, false, f)          //@ diag("bool-compare: use assert.False")
	assert.Exactly(t, true, n)
	assert.Equal(t, true, n)                  //@ diag("bool-compare: use assert.True")
	assert.Equal(t, false, p)                 //@ diag("bool-compare: use assert.False")
	assert.Equal(t, true, b, "message %d", n) //@ diag("bool-compare: use assert.True")
	require.Equal(t, false, b)                //@ diag("bool-compare: use require.False")
	require.NotEqual(t, false, b)             //@ diag("bool-compare: use require.True")
	assert.True(t, b == true)                 //@ diag("bool-compare: need to simplify the assertion")
	assert.True(t, b == false)                //@ diag("bool-compare: use assert.False")
	assert.True(t, b != false)                //@ diag("bool-compare: need to simplify the assertion")
	assert.True(t, b != true)                 //@ diag("bool-compare: use assert.False")
	assert.True(t, !b)                        //@ diag("bool-compare: use assert.False")
	assert.False(t, b == true)                //@ diag("bool-compare: need to simplify the assertion")
	assert.False(t, b != true)                //@ diag("bool-compare: use assert.True")
	assert.False(t, !b)                       //@ diag("bool-compare: use assert.True")
	assert.True(t, f == true)                 //@ diag("bool-compare: need to simplify the assertion")
	assert.False(t, f != true)                //@ diag("bool-compare: use assert.True")
	assert.True(t, n == 1)                    //@ diag("compares: use assert.Equal")
	assert.True(t, true == b)                 //@ diag("bool-compare: need to simplify the assertion")
	assert.False(t, false == b)               //@ diag("bool-compare: use assert.True")
	assert.True(t, b)
	assert.False(t, b)
	assert.True(t, b == true, "message") //@ diag("bool-compare: need to simplify the assertion")
}
