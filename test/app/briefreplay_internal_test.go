package app

import (
	"strings"
	"testing"
)

func TestABriefReplayKeepsEveryVerdictAndTheReasonOfASkip(t *testing.T) {
	full := strings.Join([]string{
		`{"Action":"start","Package":"m/p"}`,
		`{"Action":"run","Package":"m/p","Test":"TestA"}`,
		`{"Action":"output","Package":"m/p","Test":"TestA","Output":"says \"Test\":\"TestB\" and \"Action\":\"skip\"\n"}`,
		`{"Action":"pass","Package":"m/p","Test":"TestA","Elapsed":1.5}`,
		`{"Action":"run","Package":"m/p","Test":"TestB"}`,
		`{"Action":"output","Package":"m/p","Test":"TestB","Output":"    b_test.go:3: needs root\n"}`,
		`{"Action":"skip","Package":"m/p","Test":"TestB","Elapsed":0}`,
		`{"Action":"output","Package":"m/p","Output":"ok  \tm/p\t(cached)\n"}`,
		`{"Action":"pass","Package":"m/p","Elapsed":0}`,
	}, "\n") + "\n"
	lines := strings.SplitAfter(full, "\n")
	want := strings.Join(append(append([]string{}, lines[:2]...), lines[3:]...), "")
	if got := string(briefEvents([]byte(full))); got != want {
		t.Fatalf("got\n%swant\n%s", got, want)
	}
}
