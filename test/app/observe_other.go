//go:build !linux

package app

func waitedChildren(int) (int64, bool) { return 0, false }
