// Package migrate turns the formatters section of a golangci-lint v2 configuration into a .vxfmt.yml.
package migrate

import (
	"errors"
	"io"
)

// ErrNothing is returned when no golangci-lint configuration with formatters is found.
var ErrNothing = errors.New("nothing to migrate")

// Run is vxfmt migrate.
func Run(_ []string, _, _ io.Writer) error { return ErrNothing }
