//go:build !unix

package app

func deviceOf(string) (uint64, bool) { return 0, false }
