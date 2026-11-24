//go:build !linux && !darwin

package cache

import "io/fs"

func changeTime(fs.FileInfo) int64 { return 0 }
