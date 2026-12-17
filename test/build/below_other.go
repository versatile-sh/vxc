//go:build !unix

package build

import "os/exec"

func startBelow(_ *exec.Cmd, start func() error) error { return start() }
