//go:build !linux

package build

import "io/fs"

func inode(fs.FileInfo) string { return "" }

func changeTime(fs.FileInfo) string { return "" }

func roomFor(string, uint64) bool { return false }
