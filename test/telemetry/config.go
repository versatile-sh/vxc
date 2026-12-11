package telemetry

import (
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Config is where and how to export: the two signal URLs, headers, resource attributes and the request timeout.
type Config struct {
	TracesURL  string
	MetricsURL string
	Headers    map[string]string
	Service    string
	Resource   map[string]string
	Timeout    time.Duration
}

// ConfigFromEnv reads the standard OTEL_EXPORTER_OTLP_* variables, with flagURL (a base endpoint) winning over them;
// it reports false when export is off.
func ConfigFromEnv(getenv func(string) string, flagURL string) (Config, bool) {
	if strings.EqualFold(getenv("OTEL_SDK_DISABLED"), "true") {
		return Config{}, false
	}
	base := flagURL
	if base == "" {
		base = getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	}
	c := Config{
		TracesURL:  signalURL(base, flagURL, getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"), "v1/traces"),
		MetricsURL: signalURL(base, flagURL, getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"), "v1/metrics"),
		Headers:    pairs(getenv("OTEL_EXPORTER_OTLP_HEADERS")),
		Service:    "vxtest",
		Resource:   pairs(getenv("OTEL_RESOURCE_ATTRIBUTES")),
		Timeout:    10 * time.Second,
	}
	if c.TracesURL == "" && c.MetricsURL == "" {
		return Config{}, false
	}
	if s := c.Resource["service.name"]; s != "" {
		c.Service = s
	}
	if s := getenv("OTEL_SERVICE_NAME"); s != "" {
		c.Service = s
	}
	if ms, err := strconv.Atoi(getenv("OTEL_EXPORTER_OTLP_TIMEOUT")); err == nil && ms > 0 {
		c.Timeout = time.Duration(ms) * time.Millisecond
	}
	return c, true
}

func signalURL(base, flagURL, specific, path string) string {
	switch {
	case flagURL == "" && specific != "":
		return specific
	case base == "":
		return ""
	}
	return strings.TrimRight(base, "/") + "/" + path
}

func pairs(s string) map[string]string {
	out := map[string]string{}
	for _, kv := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(kv, "=")
		k = strings.TrimSpace(k)
		if !ok || k == "" {
			continue
		}
		if d, err := url.PathUnescape(strings.TrimSpace(v)); err == nil {
			v = d
		}
		out[k] = strings.TrimSpace(v)
	}
	return out
}
