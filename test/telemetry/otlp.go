package telemetry

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"
)

type kv struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

func str(k, v string) kv          { return kv{k, map[string]string{"stringValue": v}} }
func boolean(k string, v bool) kv { return kv{k, map[string]bool{"boolValue": v}} }
func integer(k string, v int) kv {
	return kv{k, map[string]string{"intValue": strconv.Itoa(v)}}
}

type otlpStatus struct {
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

type otlpSpan struct {
	TraceID      string     `json:"traceId"`
	SpanID       string     `json:"spanId"`
	ParentSpanID string     `json:"parentSpanId,omitempty"`
	Name         string     `json:"name"`
	Kind         int        `json:"kind"`
	Start        string     `json:"startTimeUnixNano"`
	End          string     `json:"endTimeUnixNano"`
	Attributes   []kv       `json:"attributes"`
	Status       otlpStatus `json:"status"`
}

type scope struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}

type resource struct {
	Attributes []kv `json:"attributes"`
}

func nano(t time.Time) string { return strconv.FormatInt(t.UnixNano(), 10) }

func (r *Run) spanID(key string) string {
	sum := sha256.Sum256([]byte(r.TraceID + "/" + key))
	return hex.EncodeToString(sum[:8])
}

func (r *Run) traceID() string {
	if r.TraceID != "" {
		return r.TraceID
	}
	sum := sha256.Sum256([]byte(r.Started.String() + r.Revision))
	return hex.EncodeToString(sum[:16])
}

func (r *Run) resourceFor(c Config) resource {
	attrs := []kv{str("service.name", c.Service), str("telemetry.sdk.name", "vxtest"), str("telemetry.sdk.language", "go")}
	if r.Vxtest != "" {
		attrs = append(attrs, str("service.version", r.Vxtest))
	}
	if r.GoVersion != "" {
		attrs = append(attrs, str("go.version", r.GoVersion))
	}
	if r.Revision != "" {
		attrs = append(attrs, str("vcs.revision", r.Revision))
	}
	keys := make([]string, 0, len(r.CI))
	for k := range r.CI {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		attrs = append(attrs, str("ci."+k, r.CI[k]))
	}
	extra := make([]string, 0, len(c.Resource))
	for k := range c.Resource {
		if k != "service.name" {
			extra = append(extra, k)
		}
	}
	slices.Sort(extra)
	for _, k := range extra {
		attrs = append(attrs, str(k, c.Resource[k]))
	}
	return resource{attrs}
}

func reasonAttrs(b *Reason) []kv {
	if b == nil {
		return nil
	}
	out := []kv{str("vxtest.selected.class", b.Class)}
	if b.File != "" {
		out = append(out, str("vxtest.selected.file", b.File))
	}
	if b.Package != "" {
		out = append(out, str("vxtest.selected.via", b.Package))
	}
	return out
}

func status(failed bool, msg string) otlpStatus {
	if failed {
		return otlpStatus{Code: 2, Message: msg}
	}
	return otlpStatus{Code: 1}
}

func (r *Run) spans() []otlpSpan {
	r.TraceID = r.traceID()
	end := r.Started.Add(time.Duration(r.WallS * float64(time.Second)))
	rootID := r.spanID("run")
	rootAttrs := []kv{
		str("vxtest.base", r.Base), boolean("vxtest.selection.all", r.Selection.All),
		integer("vxtest.selection.selected", r.Selection.Selected), integer("vxtest.selection.total", r.Selection.Total),
		integer("vxtest.exit_code", r.ExitCode), integer("vxtest.cache.hits", r.Cache.Hits), integer("vxtest.cache.misses", r.Cache.Misses),
	}
	if r.Shard != "" {
		rootAttrs = append(rootAttrs, str("vxtest.shard", r.Shard))
	}
	if r.Runner != "" {
		rootAttrs = append(rootAttrs, str("vxtest.runner", r.Runner))
	}
	spans := []otlpSpan{{TraceID: r.TraceID, SpanID: rootID, Name: "vxtest run", Kind: 1, Start: nano(r.Started), End: nano(end),
		Attributes: rootAttrs, Status: status(r.ExitCode != 0, fmt.Sprintf("exit code %d", r.ExitCode))}}
	if !r.SelectStart.IsZero() {
		spans = append(spans, otlpSpan{TraceID: r.TraceID, SpanID: r.spanID("select"), ParentSpanID: rootID, Name: "select", Kind: 1,
			Start: nano(r.SelectStart), End: nano(r.SelectEnd), Status: status(false, ""),
			Attributes: []kv{str("vxtest.phase", "select"), boolean("vxtest.selection.all", r.Selection.All), integer("vxtest.selection.selected", r.Selection.Selected)}})
	}
	byPkg := map[string][]int{}
	for i, s := range r.Spans {
		byPkg[s.Package] = append(byPkg[s.Package], i)
	}
	for _, p := range r.Packages {
		pid := r.spanID("pkg/" + p.Name)
		start, stop := r.SelectEnd, r.SelectEnd
		if start.IsZero() {
			start, stop = r.Started, r.Started
		}
		for n, i := range byPkg[p.Name] {
			s := r.Spans[i]
			if n == 0 || s.Start.Before(start) {
				start = s.Start
			}
			if n == 0 || s.End.After(stop) {
				stop = s.End
			}
		}
		base := []kv{str("vxtest.package", p.Name), str("vxtest.outcome", p.Outcome), boolean("vxtest.cached", p.Cached)}
		base = append(base, reasonAttrs(p.Because)...)
		if r.Shard != "" {
			base = append(base, str("vxtest.shard", r.Shard))
		}
		if r.Runner != "" {
			base = append(base, str("vxtest.runner", r.Runner))
		}
		spans = append(spans, otlpSpan{TraceID: r.TraceID, SpanID: pid, ParentSpanID: rootID, Name: "package " + p.Name, Kind: 1,
			Start: nano(start), End: nano(stop), Attributes: base, Status: status(p.Outcome == Fail, "package failed")})
		testParent := pid
		for n, i := range byPkg[p.Name] {
			s := r.Spans[i]
			id := r.spanID(fmt.Sprintf("phase/%s/%s/%d", p.Name, s.Phase, n))
			if s.Phase == "test" {
				testParent = id
			}
			attrs := []kv{str("vxtest.package", p.Name), str("vxtest.phase", s.Phase), boolean("vxtest.cached", false)}
			if s.Phase == "test" {
				attrs = append(attrs, str("vxtest.outcome", p.Outcome))
			}
			spans = append(spans, otlpSpan{TraceID: r.TraceID, SpanID: id, ParentSpanID: pid, Name: s.Phase + " " + p.Name, Kind: 1,
				Start: nano(s.Start), End: nano(s.End), Attributes: attrs, Status: status(s.Phase == "test" && p.Outcome == Fail, "package failed")})
		}
		if p.Cached {
			continue
		}
		for _, t := range p.Tests {
			if t.End.IsZero() {
				continue
			}
			attrs := []kv{str("vxtest.package", p.Name), str("vxtest.test", t.Name), str("vxtest.outcome", t.Outcome), boolean("vxtest.cached", false)}
			attrs = append(attrs, reasonAttrs(p.Because)...)
			if r.Shard != "" {
				attrs = append(attrs, str("vxtest.shard", r.Shard))
			}
			if r.Runner != "" {
				attrs = append(attrs, str("vxtest.runner", r.Runner))
			}
			spans = append(spans, otlpSpan{TraceID: r.TraceID, SpanID: r.spanID("test/" + p.Name + "/" + t.Name), ParentSpanID: testParent, Name: "test " + t.Name, Kind: 1,
				Start: nano(t.End.Add(-time.Duration(t.Elapsed * float64(time.Second)))), End: nano(t.End), Attributes: attrs,
				Status: status(t.Outcome == Fail, "test failed")})
		}
	}
	return spans
}

// OTLPTraces encodes the run as an OTLP/HTTP JSON ExportTraceServiceRequest: a run span with select, package, phase
// and test spans below it.
func (r *Run) OTLPTraces(c Config) ([]byte, error) {
	doc := map[string]any{"resourceSpans": []any{map[string]any{
		"resource":   r.resourceFor(c),
		"scopeSpans": []any{map[string]any{"scope": scope{"vxtest", r.Vxtest}, "spans": r.spans()}},
	}}}
	return json.Marshal(doc)
}

var bounds = []float64{0.001, 0.01, 0.1, 1, 10, 60}

type histPoint struct {
	Attributes   []kv      `json:"attributes"`
	Start        string    `json:"startTimeUnixNano"`
	Time         string    `json:"timeUnixNano"`
	Count        string    `json:"count"`
	Sum          float64   `json:"sum"`
	BucketCounts []string  `json:"bucketCounts"`
	Bounds       []float64 `json:"explicitBounds"`
	Min          float64   `json:"min"`
	Max          float64   `json:"max"`
}

func (r *Run) histogram(name, desc string, attrs []kv, values []float64) map[string]any {
	end := r.Started.Add(time.Duration(r.WallS * float64(time.Second)))
	counts := make([]int, len(bounds)+1)
	p := histPoint{Attributes: attrs, Start: nano(r.Started), Time: nano(end), Count: strconv.Itoa(len(values)), Bounds: bounds}
	for i, v := range values {
		counts[sortIndex(v)]++
		p.Sum += v
		if i == 0 || v < p.Min {
			p.Min = v
		}
		if v > p.Max {
			p.Max = v
		}
	}
	for _, c := range counts {
		p.BucketCounts = append(p.BucketCounts, strconv.Itoa(c))
	}
	return map[string]any{"name": name, "unit": "s", "description": desc,
		"histogram": map[string]any{"aggregationTemporality": 1, "dataPoints": []histPoint{p}}}
}

func sortIndex(v float64) int {
	i, _ := slices.BinarySearch(bounds, v)
	return i
}

func (r *Run) counter(name, desc string, attrs []kv, v int) map[string]any {
	end := r.Started.Add(time.Duration(r.WallS * float64(time.Second)))
	return map[string]any{"name": name, "unit": "{package}", "description": desc, "sum": map[string]any{
		"aggregationTemporality": 1, "isMonotonic": true,
		"dataPoints": []any{map[string]any{"attributes": attrs, "startTimeUnixNano": nano(r.Started), "timeUnixNano": nano(end), "asInt": strconv.Itoa(v)}}}}
}

func (r *Run) gauge(name, unit, desc string, attrs []kv, v float64) map[string]any {
	end := r.Started.Add(time.Duration(r.WallS * float64(time.Second)))
	return map[string]any{"name": name, "unit": unit, "description": desc, "gauge": map[string]any{
		"dataPoints": []any{map[string]any{"attributes": attrs, "timeUnixNano": nano(end), "asDouble": v}}}}
}

// OTLPMetrics encodes the run as an OTLP/HTTP JSON ExportMetricsServiceRequest: run, package and test durations,
// cache hits and misses, and the share of packages selected.
func (r *Run) OTLPMetrics(c Config) ([]byte, error) {
	var pkgs, tests []float64
	for _, p := range r.Packages {
		if p.Outcome == NoTests || p.Cached {
			continue
		}
		pkgs = append(pkgs, p.Elapsed)
		for _, t := range p.Tests {
			tests = append(tests, t.Elapsed)
		}
	}
	metrics := []any{
		r.gauge("vxtest.run.duration", "s", "Wall time of the run", []kv{}, r.WallS),
		r.histogram("vxtest.package.duration", "Run time of packages that ran", []kv{}, pkgs),
		r.histogram("vxtest.test.duration", "Run time of tests that ran", []kv{}, tests),
		r.counter("vxtest.cache.hits", "Packages served from the result cache", []kv{}, r.Cache.Hits),
		r.counter("vxtest.cache.misses", "Packages that ran", []kv{}, r.Cache.Misses),
		r.gauge("vxtest.selection.share", "1", "Share of packages selected", []kv{}, r.Totals.SelectedShare),
	}
	doc := map[string]any{"resourceMetrics": []any{map[string]any{
		"resource":     r.resourceFor(c),
		"scopeMetrics": []any{map[string]any{"scope": scope{"vxtest", r.Vxtest}, "metrics": metrics}},
	}}}
	return json.Marshal(doc)
}

// Export posts the traces and the metrics to the configured URLs and returns the first failure, if any. An error
// names the signal and scheme://host only, never the path, userinfo or query of the endpoint.
func (r *Run) Export(ctx context.Context, c Config, client *http.Client) error {
	var first error
	for _, s := range []struct {
		signal string
		url    string
		encode func(Config) ([]byte, error)
	}{{"traces", c.TracesURL, r.OTLPTraces}, {"metrics", c.MetricsURL, r.OTLPMetrics}} {
		if s.url == "" {
			continue
		}
		if err := r.post(ctx, c, client, s.url, s.encode); err != nil && first == nil {
			first = fmt.Errorf("%s export to %s: %w", s.signal, origin(s.url), err)
		}
	}
	return first
}

func origin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(unparsable endpoint)"
	}
	return u.Scheme + "://" + u.Host
}

func (r *Run) post(ctx context.Context, c Config, client *http.Client, target string, encode func(Config) ([]byte, error)) error {
	body, err := encode(c)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return errors.New("bad endpoint URL")
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range c.Headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode/100 != 2 {
		return errors.New(resp.Status)
	}
	return nil
}
