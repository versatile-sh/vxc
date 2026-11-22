package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/versatile-sh/vxc/test/trace"
)

type actionGraph struct {
	path string
	flag []string
}

func (o options) actionGraph() actionGraph {
	f, err := os.CreateTemp("", "vxtest-actiongraph-*.json")
	if err != nil {
		return actionGraph{}
	}
	_ = f.Close()
	return actionGraph{path: f.Name(), flag: []string{"-debug-actiongraph=" + f.Name()}}
}

func (g actionGraph) record(tr *trace.Trace, ps *os.ProcessState, rest string) {
	if g.path == "" {
		return
	}
	defer os.Remove(g.path)
	cmdCPU, err := tr.AddActionGraph(g.path)
	if err != nil || ps == nil {
		return
	}
	if left := cpuSeconds(ps) - cmdCPU; left > 0 {
		tr.Add(rest, "", 0, left, false)
	}
}

func cpuSeconds(ps *os.ProcessState) float64 {
	return (ps.UserTime() + ps.SystemTime()).Seconds()
}

func (o options) markSelected() {
	o.tr.Add(trace.Select, "", time.Since(o.startAt).Seconds(), selfCPU()-o.cpuAt, false)
}

func (o options) finishTrace(ctx context.Context, dir string, start time.Time, stderr io.Writer) {
	o.tr.Wall = time.Since(start).Seconds()
	o.tr.CPU = selfCPU() + childrenCPU()
	fmt.Fprintln(stderr, o.tr.Line())
	if o.traceFile != "" {
		if err := o.tr.Write(o.traceFile); err != nil {
			fmt.Fprintln(stderr, "vxtest: warning: trace:", err)
		}
	}
	if o.cache != "" {
		p := lastTracePath(o.cache, repoRoot(ctx, dir))
		if os.MkdirAll(filepath.Dir(p), 0o750) == nil {
			_ = o.tr.Write(p)
		}
	}
}

func lastTracePath(cacheDir, root string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(cacheDir, "traces", hex.EncodeToString(sum[:])+".json")
}
