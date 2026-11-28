// Package dial sets a field of net.Dialer that Go 1.12 deprecated, in a module older than that.
package dial

import "net"

// Literal sets the field in a composite literal.
func Literal() *net.Dialer { return &net.Dialer{DualStack: true} }

// Field reads the field.
func Field(d *net.Dialer) bool { return d.DualStack }
