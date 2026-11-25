package app

import "errors"

type findingsError struct{ code int }

func (e findingsError) Error() string { return ErrFindings.Error() }

func (e findingsError) Is(target error) bool { return target == ErrFindings }

func findingsFor(d *delegation) error {
	if d == nil || d.exitCode == 1 {
		return ErrFindings
	}
	return findingsError{code: d.exitCode}
}

func exitCode(err error) int {
	if fe, ok := errors.AsType[findingsError](err); ok {
		return fe.code
	}
	return 1
}
