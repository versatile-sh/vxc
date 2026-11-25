package errorlintoff

import (
	"errors"
	"fmt"
	"os"
)

var ErrX = errors.New("x")

func F(err error) error {
	if err == ErrX {
		return nil
	}
	if _, ok := err.(*os.PathError); ok {
		return nil
	}
	return fmt.Errorf("wrap: %v", err) // want "non-wrapping format verb for fmt.Errorf"
}

func G(a, b error) error {
	return fmt.Errorf("%w %w", a, b) // want `only one %w verb is permitted per format string`
}
