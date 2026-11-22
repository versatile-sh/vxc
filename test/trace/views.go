package trace

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"slices"
	"time"
)

type chromeEvent struct {
	Name string            `json:"name"`
	Cat  string            `json:"cat"`
	Ph   string            `json:"ph"`
	TS   int64             `json:"ts"`
	Dur  int64             `json:"dur"`
	PID  int               `json:"pid"`
	TID  int               `json:"tid"`
	Args map[string]string `json:"args,omitempty"`
}

// Chrome renders the spans in the Chrome Trace Event format (ui.perfetto.dev, chrome://tracing): one row per lane, a
// lane being a worker that runs one action at a time, so idle gaps show between bars.
func (t *Trace) Chrome() ([]byte, error) {
	t.mu.Lock()
	spans := slices.Clone(t.Spans)
	t.mu.Unlock()
	slices.SortFunc(spans, func(a, b Span) int { return a.Start.Compare(b.Start) })
	var origin time.Time
	if len(spans) > 0 {
		origin = spans[0].Start
	}
	var lanes []time.Time
	events := make([]chromeEvent, 0, len(spans))
	for _, s := range spans {
		lane := slices.IndexFunc(lanes, func(free time.Time) bool { return !free.After(s.Start) })
		if lane < 0 {
			lane = len(lanes)
			lanes = append(lanes, time.Time{})
		}
		lanes[lane] = s.End
		events = append(events, chromeEvent{Name: s.Phase + " " + s.Package, Cat: s.Phase, Ph: "X", TS: s.Start.Sub(origin).Microseconds(),
			Dur: max(1, s.End.Sub(s.Start).Microseconds()), PID: 1, TID: lane + 1, Args: map[string]string{"package": s.Package}})
	}
	return json.Marshal(map[string]any{"traceEvents": events, "displayTimeUnit": "ms"})
}

var colors = map[string]string{Select: "#8c8c8c", Compile: "#4e79a7", Link: "#f28e2b", Vet: "#76b7b2", Test: "#59a14f", Go: "#bab0ac"}

// HTML renders a self-contained page: the run's phases, then the top costliest packages as stacked CPU bars with their
// cache hits and tests run and skipped.
func (t *Trace) HTML(title string, top int) []byte {
	names := t.Slowest()
	t.mu.Lock()
	defer t.mu.Unlock()
	names = names[:min(top, len(names))]
	var most float64
	cpu := func(p *Package) float64 {
		var s float64
		for _, ph := range p.Phases {
			s += ph.CPU
		}
		return s
	}
	for _, n := range names {
		most = max(most, cpu(t.Packages[n]))
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>%s</title>
<style>:root{color-scheme:light dark;--fg:#1f2328;--bg:#fff;--muted:#59636e}@media (prefers-color-scheme:dark){:root{--fg:#e6edf3;--bg:#0d1117;--muted:#9198a1}}
body{font:14px/1.5 system-ui,sans-serif;color:var(--fg);background:var(--bg);margin:24px;max-width:1100px}table{border-collapse:collapse;width:100%%}td,th{padding:4px 8px;text-align:left;border-bottom:1px solid #8884}
.bar{display:flex;height:14px;min-width:2px}.bar span{display:block;height:100%%}.muted{color:var(--muted)}.key span{display:inline-block;width:10px;height:10px;margin:0 4px 0 12px}</style></head><body>
<h1>%s</h1><p>%.1f s wall, %.1f s CPU</p><table><tr><th>Phase</th><th>CPU s</th><th>Busy wall s</th><th>Ran</th><th>Cached</th></tr>`, html.EscapeString(title), html.EscapeString(title), t.Wall, t.CPU)
	for _, name := range order {
		if p := t.Phases[name]; p != nil {
			fmt.Fprintf(&b, "<tr><td>%s</td><td>%.2f</td><td>%.2f</td><td>%d</td><td>%d</td></tr>", name, p.CPU, p.Wall, p.Actions-p.Cached, p.Cached)
		}
	}
	b.WriteString(`</table><h2>Costliest packages</h2><p class="key">`)
	for _, name := range order {
		fmt.Fprintf(&b, `<span style="background:%s"></span>%s`, colors[name], name)
	}
	b.WriteString(`</p><table><tr><th>Package</th><th>CPU s</th><th style="width:45%">Phases</th><th>Tests run / skipped</th></tr>`)
	for _, n := range names {
		p := t.Packages[n]
		total := cpu(p)
		fmt.Fprintf(&b, `<tr><td>%s</td><td>%.2f</td><td><div class="bar" style="width:%.1f%%">`, html.EscapeString(n), total, 100*total/max(most, 1e-9))
		for _, name := range order {
			if ph := p.Phases[name]; ph != nil && total > 0 {
				fmt.Fprintf(&b, `<span title="%s %.2f s, %d cached" style="width:%.1f%%;background:%s"></span>`, name, ph.CPU, ph.Cached, 100*ph.CPU/total, colors[name])
			}
		}
		fmt.Fprintf(&b, `</div></td><td>%d / %d</td></tr>`, p.Run, p.Skipped)
	}
	b.WriteString(`</table><p class="muted">CPU from go's action graph (compile, link, vet) and the rusage of each test process; written by vxtest.</p></body></html>`)
	return b.Bytes()
}
