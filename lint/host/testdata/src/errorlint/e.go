package errorlint

import (
	"errors"
	"fmt"
	"os"
)

var ErrX = errors.New("x")

func F(err error) error {
	if err == ErrX { // want `comparing with == will fail on wrapped errors. Use errors.Is to check for a specific error`
		return nil
	}
	if _, ok := err.(*os.PathError); ok { // want `type assertion on error will fail on wrapped errors. Use errors.As to check for specific errors`
		return nil
	}
	switch err.(type) { // want `type switch on error will fail on wrapped errors. Use errors.As to check for specific errors`
	case *os.PathError:
	}
	return fmt.Errorf("wrap: %v", err) // want "non-wrapping format verb for fmt.Errorf. Use `%w` to format errors"
}

func G(a, b error) error {
	return fmt.Errorf("%w %w", a, b)
}
