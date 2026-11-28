package shapes

import (
	"errors"
	"io"
	"testing"
)

func TestOrder(t *testing.T) {
	errors.Is(io.EOF, errors.ErrUnsupported)
	errors.Is(io.EOF, local)
}
