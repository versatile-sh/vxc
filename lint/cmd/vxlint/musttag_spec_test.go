package main

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/rules/slogstyle/spectest"
)

const analyzerFailureFormat = "analyzer-failure-format: same exit 3 and empty stdout; vxlint words the failure as <package>: musttag: <error> where golangci-lint prints its runner log lines"

func TestMusttagSpecThroughVxlint(t *testing.T) {
	spectest.Score(t, "../../typed/native/musttag/testdata/spec", runVxlint, map[string]string{
		"13-arg-pos-out-of-range":  analyzerFailureFormat,
		"14-arg-pos-negative":      analyzerFailureFormat,
		"25-arg-pos-custom-bounds": analyzerFailureFormat,
		"26-arg-pos-variadic":      analyzerFailureFormat,
		"32-arg-pos-call-arity":    analyzerFailureFormat,
	})
}
