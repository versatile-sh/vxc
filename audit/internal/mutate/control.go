package mutate

import (
	"context"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/audit/report"
)

const (
	controlSlack  = 3
	controlRoom   = 10
	controlFloor  = 30 * time.Second
	rebuiltMutant = -1
)

type control struct {
	limit    time.Duration
	slow     bool
	unjudged bool
}

func (m *modRun) capTimeout(d time.Duration) time.Duration {
	if m.opts.MaxTimeout > 0 {
		return min(d, m.opts.MaxTimeout)
	}
	return d
}

func (p *pkgRun) controlled(ctx context.Context, key controlKey, limit time.Duration, mutated, plain func(time.Duration) cmdResult) cmdResult {
	was := p.controlOf(key)
	res := mutated(max(limit, was.limit))
	if !res.TimedOut || res.Capped || was.limit > 0 {
		return res
	}
	c := plain(max(controlFloor, controlRoom*limit))
	if ctx.Err() != nil {
		return cmdResult{Err: ctx.Err(), Wall: res.Wall + c.Wall}
	}
	wall := res.Wall + c.Wall
	now := control{limit: limit}
	switch {
	case c.Err != nil || c.Failed || c.TimedOut:
		now = control{unjudged: true}
	case c.Wall*controlSlack > limit:
		now.slow = true
		if now.limit = p.mod.capTimeout(max(limit, time.Duration(p.opts.TimeoutFactor*float64(c.Wall)))); now.limit > limit {
			again := mutated(now.limit)
			wall += again.Wall
			res = again
		}
	}
	p.setControl(key, now)
	res.Wall = wall
	return res
}

type controlKey struct {
	mutant int
	tests  string
}

func (p *pkgRun) controlOf(k controlKey) control {
	p.controlMu.Lock()
	defer p.controlMu.Unlock()
	return p.controls[k]
}

func (p *pkgRun) setControl(k controlKey, c control) {
	p.controlMu.Lock()
	defer p.controlMu.Unlock()
	if p.controls == nil {
		p.controls = map[controlKey]control{}
	}
	p.controls[k] = c
}

func (c control) note(m *report.Mutant) {
	switch {
	case m.Status != report.TimedOut:
	case c.unjudged:
		m.Status, m.Reason = report.Unverified, report.ReasonControlFailed
	case c.slow:
		m.Reason = report.ReasonSlowMachine
	}
}

func (p *pkgRun) settleControls() {
	p.controlMu.Lock()
	all := map[int]control{}
	for k, c := range p.controls {
		was := all[k.mutant]
		all[k.mutant] = control{slow: was.slow || c.slow, unjudged: was.unjudged || c.unjudged}
	}
	p.controlMu.Unlock()
	for i, c := range all {
		if i == rebuiltMutant || p.mutants[i].Cached {
			continue
		}
		m := p.mutants[i]
		c.note(&m)
		p.reclassify(i, m.Status)
		p.mutants[i].Reason = m.Reason
	}
}

func (st stage) key() string { return st.pkg.pkg.ImportPath + " " + strings.Join(st.names, " ") }
