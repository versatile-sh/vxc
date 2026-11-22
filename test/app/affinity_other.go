//go:build !linux

package app

import "errors"

func applyProcess(r resources) error {
	if len(r.cpuset) > 0 || r.nice != 0 {
		return errors.New("-cpuset and -nice are supported on Linux only")
	}
	return nil
}
