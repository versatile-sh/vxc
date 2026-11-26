package typedapi

// LoggercheckSettings are the linters.settings.loggercheck keys golangci-lint 2.15.0 reads; the five logger switches
// default to true.
type LoggercheckSettings struct {
	Kitlog, Klog, Logr, Slog, Zap  bool
	RequireStringKey, NoPrintfLike bool
	Rules                          []string
}

// DecodeLoggercheck reads a linters.settings.loggercheck entry loosely, as golangci-lint does, refusing unknown keys.
func DecodeLoggercheck(m map[string]any) (LoggercheckSettings, error) {
	d := newLooseDecoder("loggercheck", m, "kitlog", "klog", "logr", "slog", "zap", "require-string-key", "no-printf-like", "rules")
	s := LoggercheckSettings{
		Kitlog: d.bool("kitlog", true), Klog: d.bool("klog", true), Logr: d.bool("logr", true),
		Slog: d.bool("slog", true), Zap: d.bool("zap", true),
		RequireStringKey: d.bool("require-string-key", false), NoPrintfLike: d.bool("no-printf-like", false),
		Rules: d.strings("rules"),
	}
	return s, d.err
}
