//go:build !unix

package app

import "os"

func deviceOf(string) (any, bool) { return nil, false }

func ownedByCaller(os.FileInfo) bool { return true }
