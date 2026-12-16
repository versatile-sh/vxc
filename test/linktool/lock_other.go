//go:build !unix

package linktool

func lock(string) (func(), error) { return nil, ErrNotCovered }
