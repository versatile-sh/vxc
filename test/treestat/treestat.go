// Package treestat names the state of every file below a directory by what lstat tells of it, so that two equal digests
// mean that no file was written, added, removed, replaced or given other permissions in between.
package treestat

import "errors"

// Tree is the state of a directory: Digest covers each path below it and Newest is the latest time stamp among the files,
// in nanoseconds since 1970.
type Tree struct {
	Digest string
	Newest int64
	Files  int
}

// ErrUnknown is returned for a directory whose state lstat cannot tell: too many files, a symbolic link that leaves it,
// another file system mounted inside, one without change times, or a file nobody may look at.
var ErrUnknown = errors.New("treestat: the state of the tree cannot be told")
