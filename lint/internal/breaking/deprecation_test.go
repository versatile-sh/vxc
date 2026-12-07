package breaking_test

import (
	"strings"
	"testing"
)

const goconstDeprecation = "level=warning msg=\"[config_reader] The configuration option `linters.settings.goconst.ignore-strings` is deprecated, please use `linters.settings.goconst.ignore-string-values`.\"\n"

func TestGoconstDeprecationIsPrintedOnceWhereverTheEngineRuns(t *testing.T) {
	lean, _ := buildLean(t)
	src := "package m\n\nfunc F() []string { return []string{\"abcd\", \"abcd\", \"abcd\"} }\n"
	for _, enabled := range []string{"goconst", "gochecknoinits"} {
		cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + enabled + "]\n  settings:\n    goconst:\n      ignore-strings: '[unclosed'\n"
		dir := materialize(t, map[string]string{"go.mod": goMod, "m.go": src, ".golangci.yml": cfg})
		env := []string{"XDG_CACHE_HOME=" + t.TempDir()}
		args := []string{"-no-cache", "."}
		t.Cleanup(func() { runBinary(t, lean, dir, env, "daemon", "-stop") })
		for name, r := range map[string]result{
			"in process":           run(t, dir, env, append([]string{"-typed-engine", "inprocess"}, args...)...),
			"subprocess":           run(t, dir, env, append([]string{"-typed-engine", "subprocess"}, args...)...),
			"lean binary, auto":    runBinary(t, lean, dir, env, args...),
			"lean binary, daemon":  runBinary(t, lean, dir, env, append([]string{"-typed-engine", "daemon"}, args...)...),
			"lean binary, daemon2": runBinary(t, lean, dir, env, append([]string{"-typed-engine", "daemon"}, args...)...),
		} {
			noCrash(t, r)
			if n := strings.Count(r.stderr, goconstDeprecation); n != 1 {
				t.Errorf("%s with %s enabled: the deprecation printed %d times, want once; stderr:\n%s", name, enabled, n, r.stderr)
			}
			if !strings.HasPrefix(r.stderr, goconstDeprecation) {
				t.Errorf("%s with %s enabled: the deprecation is not the first line, as golangci-lint's config reader prints it; stderr:\n%s", name, enabled, r.stderr)
			}
		}
	}
}
