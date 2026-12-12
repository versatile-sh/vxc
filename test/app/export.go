package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/test/selection"
	"github.com/versatile-sh/vxc/test/telemetry"
)

func (o options) collector(start time.Time) *telemetry.Collector {
	_, otel := telemetry.ConfigFromEnv(os.Getenv, o.otlp)
	if !otel && o.junit == "" && o.report == "" {
		return nil
	}
	meta := telemetry.Meta{Vxtest: buildVersion(), Base: o.base, CI: telemetry.CIEnv(os.Getenv), Runner: telemetry.RunnerEnv(os.Getenv)}
	if o.since != "" {
		meta.Base = o.since
	}
	if o.res.shards > 0 {
		meta.Shard = fmt.Sprintf("%d/%d", o.res.shard, o.res.shards)
	}
	return telemetry.NewCollector(start, meta)
}

func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func headRevision(ctx context.Context, dir string) string {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func allSelected(n int) (telemetry.Selection, map[string]telemetry.Reason) {
	return telemetry.Selection{All: true, Total: n, Selected: n, Why: []telemetry.Reason{{Class: "flag", File: "-all"}}}, nil
}

func planSelection(plan Plan) (telemetry.Selection, map[string]telemetry.Reason) {
	r := plan.Result
	sel := telemetry.Selection{All: r.All, Total: r.Total, Selected: len(r.Selected), Why: reasons(r.Why), Files: reasons(r.Files)}
	if r.All {
		sel.Selected = r.Total
	}
	because := make(map[string]telemetry.Reason, len(r.Selected))
	for _, s := range r.Selected {
		because[s.Package] = reason(s.Trigger)
	}
	return sel, because
}

func reason(t selection.Trigger) telemetry.Reason {
	return telemetry.Reason{Class: string(t.Class), File: t.File, Package: t.Package}
}

func reasons(ts []selection.Trigger) []telemetry.Reason {
	out := make([]telemetry.Reason, 0, len(ts))
	for _, t := range ts {
		out = append(out, reason(t))
	}
	return out
}

func (o options) exportRun(ctx context.Context, dir string, exit int, stderr io.Writer) {
	if o.rep == nil {
		return
	}
	rev := os.Getenv("GITHUB_SHA")
	if rev == "" {
		rev = headRevision(ctx, dir)
	}
	o.rep.SetMeta(func(m *telemetry.Meta) {
		m.Revision = rev
		if m.GoVersion == "" {
			m.GoVersion = runtimeGo()
		}
	})
	run := o.rep.Finish(o.tr, exit)
	for _, f := range []struct {
		path   string
		encode func() ([]byte, error)
	}{{o.report, run.JSON}, {o.junit, run.JUnit}} {
		if f.path == "" {
			continue
		}
		raw, err := f.encode()
		if err == nil {
			err = os.WriteFile(f.path, raw, 0o600)
		}
		if err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: report:", err)
		}
	}
	cfg, ok := telemetry.ConfigFromEnv(os.Getenv, o.otlp)
	if !ok {
		return
	}
	if err := run.Export(ctx, cfg, &http.Client{Timeout: cfg.Timeout}); err != nil {
		fmt.Fprintln(stderr, "vxtest: warning: otlp export:", err)
	}
}

func runtimeGo() string { return runtime.Version() }
