package telemetry_test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/telemetry"
)

func golden(t *testing.T, name string, got []byte, pretty bool) {
	t.Helper()
	if pretty {
		var b bytes.Buffer
		if err := json.Indent(&b, got, "", " "); err != nil {
			t.Fatal(err)
		}
		got = append(b.Bytes(), '\n')
	}
	want, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from the golden file:\n%s", name, got)
	}
}

var cfg = telemetry.Config{Service: "vxtest", Resource: map[string]string{"deployment.environment": "ci"}, Timeout: time.Second}

func TestReportGolden(t *testing.T) {
	raw, err := fixture().JSON()
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "report.golden.json", raw, false)
}

func TestJUnitGolden(t *testing.T) {
	raw, err := fixture().JUnit()
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "junit.golden.xml", raw, false)
	var parsed struct {
		Tests    int `xml:"tests,attr"`
		Failures int `xml:"failures,attr"`
		Skipped  int `xml:"skipped,attr"`
	}
	if err := xml.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Tests != 5 || parsed.Failures != 2 || parsed.Skipped != 1 {
		t.Fatalf("totals %+v, want 5 tests, 2 failures, 1 skipped", parsed)
	}
	if bytes.ContainsRune(raw, 0) {
		t.Fatal("control character in XML")
	}
}

func TestOTLPGolden(t *testing.T) {
	r := fixture()
	traces, err := r.OTLPTraces(cfg)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "otlp-traces.golden.json", traces, true)
	metrics, err := r.OTLPMetrics(cfg)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "otlp-metrics.golden.json", metrics, true)
}

type received struct {
	path   string
	header http.Header
	body   map[string]any
}

func receiver(t *testing.T, status int) (*httptest.Server, func() []received) {
	t.Helper()
	var mu sync.Mutex
	var got []received
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("body is not JSON: %v", err)
		}
		mu.Lock()
		got = append(got, received{r.URL.Path, r.Header, body})
		mu.Unlock()
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []received { mu.Lock(); defer mu.Unlock(); return append([]received(nil), got...) }
}

func attrs(m map[string]any) map[string]string {
	out := map[string]string{}
	list, _ := m["attributes"].([]any)
	for _, a := range list {
		kv := a.(map[string]any)
		for _, v := range kv["value"].(map[string]any) {
			out[kv["key"].(string)] = toString(v)
		}
	}
	return out
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	raw, _ := json.Marshal(v)
	return string(raw)
}

func TestExportToReceiver(t *testing.T) {
	srv, got := receiver(t, 200)
	c, ok := telemetry.ConfigFromEnv(func(k string) string {
		return map[string]string{
			"OTEL_EXPORTER_OTLP_ENDPOINT": srv.URL + "/",
			"OTEL_EXPORTER_OTLP_HEADERS":  "x-honeycomb-team=secret%20key, other=1",
			"OTEL_SERVICE_NAME":           "ci-tests",
			"OTEL_RESOURCE_ATTRIBUTES":    "team=core,service.name=ignored",
		}[k]
	}, "")
	if !ok {
		t.Fatal("export is off")
	}
	if err := fixture().Export(t.Context(), c, srv.Client()); err != nil {
		t.Fatal(err)
	}
	reqs := got()
	if len(reqs) != 2 || reqs[0].path != "/v1/traces" || reqs[1].path != "/v1/metrics" {
		t.Fatalf("requests %+v, want /v1/traces then /v1/metrics", reqs)
	}
	if h := reqs[0].header; h.Get("X-Honeycomb-Team") != "secret key" || h.Get("Other") != "1" || h.Get("Content-Type") != "application/json" {
		t.Fatalf("headers %v", h)
	}
	rs := reqs[0].body["resourceSpans"].([]any)[0].(map[string]any)
	res := attrs(rs["resource"].(map[string]any))
	for k, v := range map[string]string{"service.name": "ci-tests", "team": "core", "go.version": "go1.27.3", "vcs.revision": "abc123", "ci.provider": "github", "ci.run_id": "42"} {
		if res[k] != v {
			t.Errorf("resource %s = %q, want %q", k, res[k], v)
		}
	}
	spans := rs["scopeSpans"].([]any)[0].(map[string]any)["spans"].([]any)
	byName := map[string]map[string]any{}
	for _, s := range spans {
		m := s.(map[string]any)
		byName[m["name"].(string)] = m
	}
	for _, name := range []string{"vxtest run", "select", "package example.com/m/x", "compile example.com/m/x", "test example.com/m/x", "test TestA", "test TestB", "package example.com/m/y"} {
		if byName[name] == nil {
			t.Fatalf("no span %q in %v", name, keys(byName))
		}
	}
	if byName["test TestC"] == nil || byName["test TestD"] != nil {
		t.Fatal("a skipped test that ran gets a span, a test of a cached package does not")
	}
	root := byName["vxtest run"]
	if root["parentSpanId"] != nil && root["parentSpanId"] != "" {
		t.Fatal("run span has a parent")
	}
	pkg := byName["package example.com/m/x"]
	if pkg["parentSpanId"] != root["spanId"] || pkg["traceId"] != root["traceId"] {
		t.Fatal("package span is not a child of the run span in one trace")
	}
	if byName["test TestB"]["parentSpanId"] != byName["test example.com/m/x"]["spanId"] {
		t.Fatal("test span is not a child of its package test phase span")
	}
	want := map[string]map[string]string{
		"package example.com/m/x": {"vxtest.package": "example.com/m/x", "vxtest.outcome": "fail", "vxtest.cached": "false", "vxtest.selected.class": "go", "vxtest.selected.file": "x/x.go", "vxtest.shard": "1/2", "vxtest.runner": "runner-1"},
		"package example.com/m/y": {"vxtest.cached": "true", "vxtest.selected.class": "dependent", "vxtest.selected.via": "example.com/m/x"},
		"test TestB":              {"vxtest.test": "TestB", "vxtest.outcome": "fail", "vxtest.package": "example.com/m/x", "vxtest.selected.file": "x/x.go"},
	}
	for name, kv := range want {
		a := attrs(byName[name])
		for k, v := range kv {
			if a[k] != v {
				t.Errorf("%s: %s = %q, want %q", name, k, a[k], v)
			}
		}
	}
	if st := byName["test TestB"]["status"].(map[string]any)["code"]; st != float64(2) {
		t.Errorf("failed test status %v, want 2", st)
	}
	metrics := reqs[1].body["resourceMetrics"].([]any)[0].(map[string]any)["scopeMetrics"].([]any)[0].(map[string]any)["metrics"].([]any)
	var names []string
	for _, m := range metrics {
		names = append(names, m.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "vxtest.run.duration,vxtest.package.duration,vxtest.test.duration,vxtest.cache.hits,vxtest.cache.misses,vxtest.selection.share" {
		t.Fatalf("metrics %v", names)
	}
}

func keys(m map[string]map[string]any) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestExportFailureIsAnError(t *testing.T) {
	srv, _ := receiver(t, 503)
	err := fixture().Export(t.Context(), telemetry.Config{TracesURL: srv.URL + "/v1/traces", Timeout: time.Second}, srv.Client())
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("err %v, want a 503", err)
	}
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	if err := fixture().Export(t.Context(), telemetry.Config{MetricsURL: dead.URL, Timeout: time.Second}, &http.Client{Timeout: time.Second}); err == nil {
		t.Fatal("a dead endpoint exports without error")
	}
}

func TestConfigFromEnv(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	cases := []struct {
		name    string
		env     map[string]string
		flag    string
		ok      bool
		traces  string
		metrics string
	}{
		{"unset", nil, "", false, "", ""},
		{"base", map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://h:4318"}, "", true, "http://h:4318/v1/traces", "http://h:4318/v1/metrics"},
		{"flag wins", map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://h:4318"}, "http://f/", true, "http://f/v1/traces", "http://f/v1/metrics"},
		{"signal url verbatim", map[string]string{"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "http://t/x"}, "", true, "http://t/x", ""},
		{"disabled", map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://h", "OTEL_SDK_DISABLED": "true"}, "", false, "", ""},
	}
	for _, c := range cases {
		got, ok := telemetry.ConfigFromEnv(env(c.env), c.flag)
		if ok != c.ok || got.TracesURL != c.traces || got.MetricsURL != c.metrics {
			t.Errorf("%s: %+v %v", c.name, got, ok)
		}
	}
	got, _ := telemetry.ConfigFromEnv(env(map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://h", "OTEL_EXPORTER_OTLP_TIMEOUT": "250"}), "")
	if got.Timeout != 250*time.Millisecond || got.Service != "vxtest" {
		t.Errorf("timeout %v service %q", got.Timeout, got.Service)
	}
}

func TestCIEnv(t *testing.T) {
	got := telemetry.CIEnv(func(k string) string {
		return map[string]string{"GITHUB_ACTIONS": "true", "GITHUB_REPOSITORY": "o/r", "GITHUB_RUN_ID": "7", "GITHUB_SHA": "abc"}[k]
	})
	if got["provider"] != "github" || got["repository"] != "o/r" || got["run_id"] != "7" || got["revision"] != "abc" {
		t.Fatalf("%v", got)
	}
	if len(telemetry.CIEnv(func(string) string { return "" })) != 0 {
		t.Fatal("CI attributes outside CI")
	}
}

func TestRunnerEnv(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"github name", map[string]string{"GITHUB_ACTIONS": "true", "RUNNER_NAME": "r-7", "RUNNER_OS": "Linux"}, "r-7"},
		{"github os fallback", map[string]string{"GITHUB_ACTIONS": "true", "RUNNER_OS": "Linux"}, "Linux"},
		{"gitlab", map[string]string{"GITLAB_CI": "true", "CI_RUNNER_DESCRIPTION": "shared-1"}, "shared-1"},
		{"outside ci ignores a stray runner name", map[string]string{"RUNNER_NAME": "r-7", "HOSTNAME": "box", "USER": "me"}, ""},
	}
	for _, c := range cases {
		if got := telemetry.RunnerEnv(func(k string) string { return c.env[k] }); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestParseEvents(t *testing.T) {
	out, elapsed, tests, text := telemetry.ParseEvents(ranStream())
	if out != "fail" || elapsed != 0.8 || len(tests) != 3 {
		t.Fatalf("%q %v %d", out, elapsed, len(tests))
	}
	if tests[1].Name != "TestB" || !strings.Contains(tests[1].Output, "got 1, want 2") || tests[0].Output != "" || text != "" {
		t.Fatalf("%+v %q", tests, text)
	}
	_, _, none, broken := telemetry.ParseEvents(brokenStream())
	if len(none) != 0 || !strings.Contains(broken, "syntax error") {
		t.Fatalf("%q", broken)
	}
}

func TestExportErrorsNeverShowUserinfoPathOrQuery(t *testing.T) {
	srv, _ := receiver(t, 500)
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL
	dead.Close()
	for name, base := range map[string]string{"status": srv.URL, "refused": deadURL} {
		host := strings.TrimPrefix(base, "http://")
		secret := "http://user:pw@" + host + "/key-PATHSECRET/v1/traces?token=QUERYSECRET"
		err := fixture().Export(t.Context(), telemetry.Config{TracesURL: secret, MetricsURL: strings.Replace(secret, "traces", "metrics", 1), Timeout: time.Second}, &http.Client{Timeout: time.Second})
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		for _, leak := range []string{"user:pw", "pw@", "PATHSECRET", "QUERYSECRET", "token="} {
			if strings.Contains(err.Error(), leak) {
				t.Errorf("%s: error %q shows %q", name, err, leak)
			}
		}
		if !strings.Contains(err.Error(), "traces export to http://"+host) {
			t.Errorf("%s: error %q names neither the signal nor the host", name, err)
		}
	}
	bad := fixture().Export(t.Context(), telemetry.Config{TracesURL: "http://u:p@bad host/x?token=QUERYSECRET", Timeout: time.Second}, &http.Client{Timeout: time.Second})
	if bad == nil || strings.Contains(bad.Error(), "QUERYSECRET") || strings.Contains(bad.Error(), "u:p") {
		t.Errorf("unparsable URL error %v", bad)
	}
}
