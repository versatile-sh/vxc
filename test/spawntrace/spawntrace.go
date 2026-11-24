// Package spawntrace runs a command under a tracer that lists the files the command and every process it starts open,
// stat, read as links or execute, which a test log cannot see.
package spawntrace

import "errors"

// Read is one file access of a traced command: Op is "open" for content (open, execute, readlink) or "stat" for
// existence and metadata, and Path is absolute.
type Read struct {
	Op   string
	Path string
}

// Trace is what Run saw under the roots: the distinct reads, sorted, and whether none could be missed.
type Trace struct {
	Reads    []Read
	Complete bool
}

// ErrUnsupported is returned by Run when the command did not run because tracing is unavailable here.
var ErrUnsupported = errors.New("spawntrace: tracing unavailable")

const launchArg = "spawntrace-launch"
