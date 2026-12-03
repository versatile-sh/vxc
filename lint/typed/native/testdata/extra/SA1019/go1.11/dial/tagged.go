//go:build go1.12

package dial

import "net"

// TaggedLiteral sets the field in a file whose build constraint raises its Go version.
func TaggedLiteral() *net.Dialer { return &net.Dialer{DualStack: true} }

// TaggedField reads the field in the same file.
func TaggedField(d *net.Dialer) bool { return d.DualStack }
