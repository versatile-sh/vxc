package errorlintnoerrorf

import (
	"errors"
	"fmt"
)

var ErrX = errors.New("x")

func F(err error) error {
	if err == ErrX { // want `comparing with ==`
		return nil
	}
	return fmt.Errorf("wrap: %v", err)
}
