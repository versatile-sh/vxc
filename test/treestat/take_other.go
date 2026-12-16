//go:build !linux

package treestat

// Take reports the state of the files below root; it is known on Linux alone.
func Take(string, int, ...string) (Tree, error) { return Tree{}, ErrUnknown }
