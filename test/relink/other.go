//go:build !unix

package relink

// NeedFullError is the reason why a change cannot be patched and the package needs a full link.
type NeedFullError string

// Error returns the reason.
func (e NeedFullError) Error() string { return "full link needed: " + string(e) }

// Request names the state and the binary of the last full link, the changed archives and the binary to write.
type Request struct {
	State, Base, Output string
	Changed             map[string]string
	Workers             int
	Step                func(name string)
}

// Patch always needs the full link on this system.
func Patch(Request) ([]string, error) { return nil, NeedFullError("this system is not covered") }
