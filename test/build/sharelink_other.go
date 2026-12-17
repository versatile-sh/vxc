//go:build !linux

package build

import (
	"context"
	"errors"
)

type linkProcess struct{}

func startLinkProcess(context.Context, string, []string) (*linkProcess, error) {
	return nil, errors.ErrUnsupported
}

func (*linkProcess) close() {}

func (*linkProcess) link(context.Context, string, []string) error { return errors.ErrUnsupported }
