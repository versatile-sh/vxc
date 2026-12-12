// Package inittrace measures the package initialisation of a test binary, so a tool's tests can hold its start-up work
// under a budget.
package inittrace

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// ProbeEnv is set to 1 in the environment of the binary Measure starts; its TestMain exits at once when it sees it.
const ProbeEnv = "VXC_INITTRACE_PROBE"

// Work is what every package init of a binary did, from GODEBUG=inittrace=1.
type Work struct {
	Allocs int64
	Bytes  int64
}

// Measure starts the test binary exe in environ plus GODEBUG=inittrace=1 and ProbeEnv=1 and sums the work of every
// package init.
func Measure(ctx context.Context, exe string, environ []string) (Work, error) {
	return measure(ctx, exe, environ, Parse)
}

// MeasureOutsideStd is Measure without the standard library, whose init work varies between runs and Go releases.
func MeasureOutsideStd(ctx context.Context, exe string, environ []string) (Work, error) {
	return measure(ctx, exe, environ, ParseOutsideStd)
}

func measure(ctx context.Context, exe string, environ []string, parse func([]byte) (Work, error)) (Work, error) {
	cmd := exec.CommandContext(ctx, exe)
	cmd.Env = append(slices.Clone(environ), "GODEBUG=inittrace=1", ProbeEnv+"=1")
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return Work{}, fmt.Errorf("%s: %w: %s", exe, err, errOut.String())
	}
	return parse(errOut.Bytes())
}

// Parse sums the bytes and allocations of every "init" line of a GODEBUG=inittrace=1 trace.
func Parse(trace []byte) (Work, error) {
	return parse(trace, func(string) bool { return true })
}

// ParseOutsideStd is Parse over the packages that are not in the standard library: the main package and every path whose first element has a dot.
func ParseOutsideStd(trace []byte) (Work, error) {
	return parse(trace, func(pkg string) bool {
		first, _, _ := strings.Cut(pkg, "/")
		return pkg == "main" || strings.Contains(first, ".")
	})
}

func parse(trace []byte, keep func(pkg string) bool) (Work, error) {
	var w Work
	sc := bufio.NewScanner(bytes.NewReader(trace))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 11 || f[0] != "init" || f[8] != "bytes," || f[10] != "allocs" || !keep(f[1]) {
			continue
		}
		b, errB := strconv.ParseInt(f[7], 10, 64)
		a, errA := strconv.ParseInt(f[9], 10, 64)
		if errB != nil || errA != nil {
			return Work{}, fmt.Errorf("inittrace: bad line %q", sc.Text())
		}
		w.Bytes += b
		w.Allocs += a
	}
	return w, sc.Err()
}
