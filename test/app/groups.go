package app

import (
	"context"
	"os/exec"
	"sync"
)

type groupsKey struct{}

var groupReports sync.Map

// WithProcessGroups returns a context that makes Test start each test binary in its own process group, where the platform has one, and call report with that group's id once the binary has started.
func WithProcessGroups(ctx context.Context, report func(pgid int)) context.Context {
	return context.WithValue(ctx, groupsKey{}, report)
}

type startKey struct{}

// WithTestStarted returns a context that makes Test call report each time a test binary has started, from several goroutines at once: from the first call on, a package is built.
func WithTestStarted(ctx context.Context, report func()) context.Context {
	return context.WithValue(ctx, startKey{}, report)
}

func grouped(ctx context.Context, cmd *exec.Cmd) {
	group, _ := ctx.Value(groupsKey{}).(func(int))
	if group != nil && !ownGroup(cmd) {
		group = nil
	}
	start, _ := ctx.Value(startKey{}).(func())
	if group == nil && start == nil {
		return
	}
	groupReports.Store(cmd, func(pgid int) {
		if group != nil {
			group(pgid)
		}
		if start != nil {
			start()
		}
	})
}

func forget(cmd *exec.Cmd) { groupReports.Delete(cmd) }

func started(cmd *exec.Cmd) {
	if report, ok := groupReports.LoadAndDelete(cmd); ok && cmd.Process != nil {
		report.(func(int))(cmd.Process.Pid)
	}
}
