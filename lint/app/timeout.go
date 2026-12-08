package app

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"time"

	"github.com/versatile-sh/vxc/kit/proc"
)

const timeoutStatus = 4

var errTimeout = errors.New(`level=error msg="Timeout exceeded: try increasing it by passing --timeout option"`)

func runTimeout(fs *flag.FlagSet, flagValue time.Duration, d *delegation, timed bool) time.Duration {
	if timed {
		return 0
	}
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == "timeout" })
	switch {
	case given:
		return flagValue
	case d != nil:
		return d.timeout
	}
	return 0
}

func guarded(limit time.Duration, out, errOut io.Writer, run func(out, errOut io.Writer) error) error {
	var o, e bytes.Buffer
	start := time.Now()
	done := make(chan error, 1)
	go func() { done <- run(&o, &e) }()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	var err error
	select {
	case err = <-done:
		if time.Since(start) >= limit {
			proc.KillAll()
			return configError{err: errTimeout, code: timeoutStatus}
		}
	case <-timer.C:
		proc.KillAll()
		return configError{err: errTimeout, code: timeoutStatus}
	}
	_, _ = errOut.Write(e.Bytes())
	_, _ = out.Write(o.Bytes())
	return err
}
