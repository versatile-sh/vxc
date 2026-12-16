//go:build !linux

package build

import (
	"io/fs"
	"os"
)

func tryLock(string, bool) (unlock func(), ok bool) { return nil, false }

func lockedFile(string, bool) (*os.File, bool) { return nil, false }

func waitLock(string) (unlock func(), ok bool) { return nil, false }

func linkCount(fs.FileInfo) int64 { return 1 }
