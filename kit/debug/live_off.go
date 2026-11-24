//go:build !vxcdebug

package debug

import "errors"

func startLive(string) (func(), error) {
	return nil, errors.New("live mode needs a build with -tags vxcdebug")
}
