package errs

import (
	"errors"
	stderrors "errors"
	"fmt"
	"unicode"
)

type Widget struct{}

func Build() {}

const named = "Named thing failed"

func all[T any](v T) error {
	if unicode.IsUpper('x') {
		return fmt.Errorf("Generic %v failed", v)
	}
	return errors.New("lowercase fine.")
}

func closures() func() error {
	return func() error {
		return stderrors.New("Closure error!")
	}
}

func names() []error {
	return []error{
		errors.New("Widget broke"),
		fmt.Errorf("Build: failed"),
		errors.New("Build() failed"),
		errors.New("HTTP failed"),
		errors.New("P384 failed"),
		errors.New("Single"),
		errors.New("Ünicode first"),
		errors.New(named),
		errors.New("ends with newline\n"),
		errors.New(""),
		fmt.Errorf("%s failed: %w", "Something", errors.New("Inner error.")),
	}
}

func (Widget) Method() error { return errors.New("Method failed") }

func (w *Widget) Other() error {
	f := func() error { return fmt.Errorf("Method wrapped: %d", 1) }
	return f()
}

//line other.go:100
func moved() error { return errors.New("Moved error.") }
