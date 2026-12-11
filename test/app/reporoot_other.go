//go:build !unix

package app

func deviceOf(string) (any, bool) { return nil, false }
