package app

import (
	"regexp"
	"testing"
)

func TestBuildFailureEventsKeepGoTestKeyOrder(t *testing.T) {
	stamp := regexp.MustCompile(`"Time":"[^"]*"`)
	rows := []struct {
		name string
		out  outcome
		want string
	}{
		{"build", buildFailed("example.com/m/v", "# example.com/m/v [example.com/m/v.test]\nv/v_test.go:5:1: undefined: x\n"),
			`{"ImportPath":"example.com/m/v [example.com/m/v.test]","Action":"build-output","Output":"# example.com/m/v [example.com/m/v.test]\n"}
{"ImportPath":"example.com/m/v [example.com/m/v.test]","Action":"build-output","Output":"v/v_test.go:5:1: undefined: x\n"}
{"ImportPath":"example.com/m/v [example.com/m/v.test]","Action":"build-fail"}
{"Time":"T","Action":"start","Package":"example.com/m/v"}
{"Time":"T","Action":"output","Package":"example.com/m/v","Output":"FAIL\texample.com/m/v [build failed]\n","OutputType":"frame"}
{"Time":"T","Action":"fail","Package":"example.com/m/v","Elapsed":0,"FailedBuild":"example.com/m/v [example.com/m/v.test]"}
`},
		{"setup", setupFailed("example.com/m/s", "example.com/m/s", "# example.com/m/s\nno Go files"),
			`{"ImportPath":"example.com/m/s","Action":"build-output","Output":"# example.com/m/s\n"}
{"ImportPath":"example.com/m/s","Action":"build-output","Output":"no Go files\n"}
{"ImportPath":"example.com/m/s","Action":"build-fail"}
{"Time":"T","Action":"start","Package":"example.com/m/s"}
{"Time":"T","Action":"output","Package":"example.com/m/s","Output":"FAIL\texample.com/m/s [setup failed]\n","OutputType":"frame"}
{"Time":"T","Action":"fail","Package":"example.com/m/s","Elapsed":0,"FailedBuild":"example.com/m/s"}
`},
	}
	for _, r := range rows {
		got := stamp.ReplaceAllString(string(r.out.output), `"Time":"T"`)
		if got != r.want {
			t.Errorf("%s:\ngot\n%s\nwant\n%s", r.name, got, r.want)
		}
	}
}
