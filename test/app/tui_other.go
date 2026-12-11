//go:build !unix

package app

import "os"

func termWidth(*os.File) (int, bool) { return 0, false }
