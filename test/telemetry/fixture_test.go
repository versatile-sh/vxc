package telemetry_test

import (
	"strings"
	"time"

	"github.com/versatile-sh/vxc/test/telemetry"
	"github.com/versatile-sh/vxc/test/trace"
)

var t0 = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

func ranStream() []byte {
	return []byte(strings.Join([]string{
		`{"Time":"2026-12-11T10:00:01.5Z","Action":"run","Package":"example.com/m/x","Test":"TestA"}`,
		`{"Time":"2026-12-11T10:00:02Z","Action":"pass","Package":"example.com/m/x","Test":"TestA","Elapsed":0.5}`,
		`{"Time":"2026-12-11T10:00:02Z","Action":"output","Package":"example.com/m/x","Test":"TestB","Output":"    x_test.go:12: got 1, want 2\n"}`,
		`{"Time":"2026-12-11T10:00:02.2Z","Action":"fail","Package":"example.com/m/x","Test":"TestB","Elapsed":0.2}`,
		`{"Time":"2026-12-11T10:00:02.2Z","Action":"output","Package":"example.com/m/x","Test":"TestC","Output":"    x_test.go:30: needs <docker> \u0000\n"}`,
		`{"Time":"2026-12-11T10:00:02.2Z","Action":"skip","Package":"example.com/m/x","Test":"TestC","Elapsed":0}`,
		`{"Time":"2026-12-11T10:00:02.3Z","Action":"fail","Package":"example.com/m/x","Elapsed":0.8}`,
	}, "\n") + "\n")
}

func cachedStream() []byte {
	return []byte(`{"Time":"2026-12-11T09:00:00Z","Action":"pass","Package":"example.com/m/y","Test":"TestD","Elapsed":0.01}` + "\n" +
		`{"Time":"2026-12-11T09:00:00Z","Action":"pass","Package":"example.com/m/y","Elapsed":0.02}` + "\n")
}

func brokenStream() []byte {
	return []byte(`{"ImportPath":"example.com/m/b","Action":"build-output","Output":"b.go:3:1: syntax error\n"}` + "\n" +
		`{"Time":"2026-12-11T10:00:01Z","Action":"fail","Package":"example.com/m/b","Elapsed":0}` + "\n")
}

func fixture() *telemetry.Run {
	meta := telemetry.Meta{Vxtest: "v1.2.3", GoVersion: "go1.27.3", Revision: "abc123", Base: "origin/main", Shard: "1/2", Runner: "runner-1",
		CI: map[string]string{"provider": "github", "run_id": "42"}}
	c := telemetry.NewCollector(t0, meta)
	c.SetSelection(telemetry.Selection{Total: 4, Selected: 3,
		Files: []telemetry.Reason{{Class: "go", File: "x/x.go"}}},
		map[string]telemetry.Reason{
			"example.com/m/x": {Class: "go", File: "x/x.go"},
			"example.com/m/y": {Class: "dependent", File: "x/x.go", Package: "example.com/m/x"},
			"example.com/m/b": {Class: "go", File: "b/b.go"},
		})
	c.MarkSelected(t0.Add(500 * time.Millisecond))
	c.AddResult("example.com/m/x", ranStream(), true, false, false)
	c.AddResult("example.com/m/y", cachedStream(), false, false, true)
	c.AddResult("example.com/m/z", nil, false, true, false)
	c.AddResult("example.com/m/b", brokenStream(), true, false, false)
	tr := trace.New()
	tr.Wall, tr.CPU = 3.5, 5
	tr.Add(trace.Compile, "example.com/m/x", 0.4, 0.6, false)
	tr.Span(trace.Compile, "example.com/m/x", t0.Add(600*time.Millisecond), t0.Add(1000*time.Millisecond))
	tr.Add(trace.Test, "example.com/m/x", 0.8, 0.7, false)
	tr.Span(trace.Test, "example.com/m/x", t0.Add(1500*time.Millisecond), t0.Add(2300*time.Millisecond))
	tr.Add(trace.Test, "example.com/m/y", 0, 0, true)
	run := c.Finish(tr, 1)
	run.TraceID = "0123456789abcdef0123456789abcdef"
	return run
}
