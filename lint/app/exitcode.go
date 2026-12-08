package app

import (
	"errors"

	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/service"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

const (
	configErrorStatus = 3
	loggedErrorStatus = 7
)

var errNoGoFiles = errors.New(typedapi.NoGoFilesLine)

func noGoFiles(d *delegation, err error) error {
	if d != nil {
		err = errNoGoFiles
	}
	return configError{err: err, code: typedapi.NoGoFilesStatus}
}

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

func allExcluded(res service.Result, scope newCode) bool {
	return !scope.on() && len(res.Errors) == 0 && res.Files > 0 && res.Excluded == res.Files
}

func everyFileExcluded(build *golang.Build, paths []string) bool {
	for _, p := range paths {
		if _, ok, err := build.Load(p); err != nil || ok {
			return false
		}
	}
	return len(paths) > 0
}
