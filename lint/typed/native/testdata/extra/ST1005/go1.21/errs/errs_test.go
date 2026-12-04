package errs

import (
	"errors"
	"testing"
)

func TestErr(t *testing.T) {
	_ = errors.New("Test error.")
}
