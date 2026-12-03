package app

import "errors"

const (
	configErrorStatus = 3
	loggedErrorStatus = 7
)

type findingsError struct{ code int }

func (e findingsError) Error() string { return ErrFindings.Error() }

func (e findingsError) Is(target error) bool { return target == ErrFindings }

type configError struct {
	err  error
	code int
}

func (e configError) Error() string { return e.err.Error() }

func (e configError) Unwrap() error { return e.err }

func (e configError) status() int {
	if e.code != 0 {
		return e.code
	}
	return configErrorStatus
}

func asConfigError(err error) error {
	if err == nil {
		return nil
	}
	return configError{err: err}
}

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
