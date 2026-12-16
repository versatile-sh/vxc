//go:build !unix

package app

import "os/exec"

func detach(*exec.Cmd) {}

func lowPriority() {}

func idlePriority() {}
