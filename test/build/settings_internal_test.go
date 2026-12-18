package build

import (
	"slices"
	"testing"
)

func TestToolsGetTheAnswersOfGoEnvOverTheirOwnEnvironment(t *testing.T) {
	environ := []string{"PATH=/bin", "GOAMD64=v1", "GOOS=linux", "GOEXPERIMENT="}
	vals := map[string]string{"GOAMD64": "v3", "GOOS": "linux", "GOARM": "7,softfloat", "GOARM64": "v9.1", "GOEXPERIMENT": "fieldtrack", "CC": "clang", "GOFLAGS": "-tags=x", "GOWASM": ""}
	want := []string{"PATH=/bin", "GOAMD64=v1", "GOOS=linux", "GOEXPERIMENT=", "CC=clang", "GOAMD64=v3", "GOARM=7,softfloat", "GOARM64=v9.1", "GOEXPERIMENT=fieldtrack"}
	if got := ToolEnviron(environ, vals); !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if got := ToolEnviron(environ[:3], nil); !slices.Equal(got, environ[:3]) {
		t.Errorf("no answers: got %q", got)
	}
}
