package testifylintmsg

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestA(t *testing.T) {
	msg := 42
	assert.Equal(t, 1, 2, msg)
}
