package app

import (
	"bytes"
	"encoding/json"
	"testing"
)

func hasPackageResultForward(stream []byte) bool {
	for line := range bytes.SplitSeq(stream, []byte("\n")) {
		var e event
		if json.Unmarshal(line, &e) == nil && e.Test == "" && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip") {
			return true
		}
	}
	return false
}

func TestHasPackageResultMatchesForwardScan(t *testing.T) {
	pass := `{"Action":"pass","Package":"p","Elapsed":1}`
	test := `{"Action":"pass","Package":"p","Test":"T"}`
	out := `{"Action":"output","Package":"p","Output":"x"}`
	for _, s := range []string{"", "\n", out, out + "\n", test + "\n" + out, pass, pass + "\n", out + "\n" + pass + "\n", pass + "\n" + out + "\n", out + "\nnot json\n" + test, "not json\n" + pass, test + "\n\n" + out + "\n\n"} {
		if got, want := hasPackageResult([]byte(s)), hasPackageResultForward([]byte(s)); got != want {
			t.Fatalf("%q: got %v, want %v", s, got, want)
		}
	}
}
