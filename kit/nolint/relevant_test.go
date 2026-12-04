package nolint_test

import (
	"testing"

	"github.com/versatile-sh/vxc/kit/nolint"
)

func TestRelevant(t *testing.T) {
	running := func(rule string) bool { return rule == "forbid-call" }
	cases := map[string]bool{
		"package p\n":                       false,
		"var nolint = 1\n":                  false,
		"// see nolint docs\n":              false,
		"x() //nolint:errcheck\n":           false,
		"x() //nolint:errcheck,forbidigo\n": true,
		"x() // nolint:forbid-call\n":       true,
		"x() //nolint\n":                    true,
		"x() //nolint:all\n":                true,
		"//\n nolint:forbid-call\n":         false,
		"x() //nolint:errcheck\r\n":         true,
		"s := \"//nolint\"\n":               false,
		"///nolint:forbid-call\n":           true,
		"// //nolint:forbid-call\n":         true,
		"//\tnolint:forbid-call\n":          false,
	}
	for src, want := range cases {
		if got := nolint.Relevant([]byte(src), running); got != want {
			t.Errorf("Relevant(%q) = %v, want %v", src, got, want)
		}
	}
}

func TestRelevantWhenTheDirectiveNamesTheRunningHostedLinter(t *testing.T) {
	running := func(rule string) bool { return rule == "forbidigo" }
	if !nolint.Relevant([]byte("x() //nolint:forbidigo // why\n"), running) {
		t.Fatal("a //nolint:forbidigo directive is not relevant while forbidigo runs")
	}
	if nolint.Relevant([]byte("x() //nolint:errcheck\n"), running) {
		t.Fatal("a //nolint:errcheck directive is relevant while only forbidigo runs")
	}
}
