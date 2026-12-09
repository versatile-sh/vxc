package spans

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/proc"
)

const argsLimit = 160

// Run is proc.Run recorded as a spawn of the span ctx carries.
func Run(ctx context.Context, cmd *exec.Cmd) error {
	m := Begin(ctx)
	err := proc.Run(cmd)
	m.Done(cmd, err)
	return err
}

// Output is cmd.Output recorded as a spawn of the span ctx carries.
func Output(ctx context.Context, cmd *exec.Cmd) ([]byte, error) {
	m := Begin(ctx)
	out, err := cmd.Output()
	m.Done(cmd, err)
	return out, err
}

// Mark is the start of one child process; the zero Mark, which Begin returns when tracing is off, records nothing.
type Mark struct {
	s      *sink
	parent uint64
	start  time.Duration
}

// Begin marks the start of a child process of the span ctx carries.
func Begin(ctx context.Context) Mark {
	f := from(ctx)
	if f == nil {
		return Mark{}
	}
	return Mark{s: f.s, parent: f.id, start: f.s.host.Elapsed()}
}

// Done records cmd, which has exited or failed to start with err, with its wall, CPU and peak RSS from wait4.
func (m Mark) Done(cmd *exec.Cmd, err error) {
	if m.s == nil {
		return
	}
	m.DoneAs(cmd.Path, cmd.Args, cmd.ProcessState, err)
}

// DoneAs is Done for a child whose command was rewritten to run it, such as under the spawn tracer: path and args are the original.
func (m Mark) DoneAs(path string, args []string, ps *os.ProcessState, err error) {
	if m.s == nil {
		return
	}
	end := m.s.host.Elapsed()
	rec := spawnRecord{V: Schema, Kind: "spawn", PID: m.s.pid, ID: m.s.host.NextID(), Parent: m.parent, Cmd: command(path), Args: summary(args),
		StartUS: m.start.Microseconds(), EndUS: end.Microseconds(), WallUS: (end - m.start).Microseconds(), Exit: -1}
	var cpu time.Duration
	switch {
	case ps != nil:
		user, sys := ps.UserTime(), ps.SystemTime()
		cpu = user + sys
		rec.UserUS, rec.SysUS, rec.CPUUS, rec.RSSKiB, rec.Exit = user.Microseconds(), sys.Microseconds(), cpu.Microseconds(), childRSSKiB(ps), ps.ExitCode()
	case err != nil:
		rec.Error = err.Error()
	}
	m.s.write(rec)
	m.s.mu.Lock()
	key := group(rec.Cmd)
	t := m.s.spawns[key]
	if t == nil {
		t = &tally{}
		m.s.spawns[key] = t
	}
	t.n++
	t.wall += end - m.start
	t.cpu += cpu
	m.s.mu.Unlock()
}

func command(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".exe")
}

func group(cmd string) string {
	if strings.HasSuffix(cmd, ".test") {
		return "*.test"
	}
	return cmd
}

func summary(args []string) string {
	if len(args) < 2 {
		return ""
	}
	s := strings.Join(redactArgs(command(args[0]), args[1:]), " ")
	if len(s) <= argsLimit {
		return s
	}
	cut := argsLimit
	for cut > 0 && s[cut]&0xC0 == 0x80 {
		cut--
	}
	return s[:cut] + "..."
}
