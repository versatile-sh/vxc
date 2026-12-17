package app

import (
	"context"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

type earlyHolds struct{ asked *build.GoHolds }

func (e *earlyHolds) start(ctx context.Context, dir string, o options, env map[string]string) {
	if e == nil || o.dry || o.remote != "" || env["GOCACHE"] == "" || env["GOCACHE"] == "off" || compileOnly(o.goFlags) || len(o.actionGraph().flag) > 0 {
		return
	}
	rf := flagsFrom(env, o.goFlags)
	o.goCache = env["GOCACHE"]
	if objs := o.objects(); rf.cover.on || rf.extra.fuzz != "" || objs == nil || objs.Remembers() {
		return
	}
	if e.asked = build.HoldsNothing(env, environ(ctx)); e.asked != nil {
		return
	}
	if in, ok := nativeInstrument(rf.envFlags, o.goFlags, dir, nil, o.stripped(env["GOFLAGS"]) != nil); ok {
		e.asked = build.AskGoHolds(ctx, dir, environ(ctx), in, o.patterns, true, time.Now())
	}
}

func (e *earlyHolds) get() *build.GoHolds {
	if e == nil {
		return nil
	}
	return e.asked
}
