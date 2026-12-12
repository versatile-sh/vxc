package app

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestUseTUI(t *testing.T) {
	tty := func(*os.File) bool { return true }
	notTTY := func(*os.File) bool { return false }
	text := options{format: "text"}
	cases := []struct {
		name   string
		o      options
		rf     goFlags
		env    map[string]string
		stdout io.Writer
		isTTY  func(*os.File) bool
		want   bool
	}{
		{"terminal", text, goFlags{}, nil, os.Stdout, tty, true},
		{"stdout is a pipe", text, goFlags{}, nil, os.Stdout, notTTY, false},
		{"stdout is not a file", text, goFlags{}, nil, &bytes.Buffer{}, tty, false},
		{"CI", text, goFlags{}, map[string]string{"CI": "true"}, os.Stdout, tty, false},
		{"GITHUB_ACTIONS", text, goFlags{}, map[string]string{"GITHUB_ACTIONS": "true"}, os.Stdout, tty, false},
		{"TERM dumb", text, goFlags{}, map[string]string{"TERM": "dumb"}, os.Stdout, tty, false},
		{"TERM xterm", text, goFlags{}, map[string]string{"TERM": "xterm-256color"}, os.Stdout, tty, true},
		{"no-tui", options{format: "text", noTUI: true}, goFlags{}, nil, os.Stdout, tty, false},
		{"json", text, goFlags{json: true}, nil, os.Stdout, tty, false},
		{"json format", options{format: "json"}, goFlags{}, nil, os.Stdout, tty, false},
		{"agent format", options{format: "agent"}, goFlags{}, nil, os.Stdout, tty, false},
		{"agent recorder", options{format: "text", rec: &recorder{agent: true}}, goFlags{}, nil, os.Stdout, tty, false},
	}
	for _, c := range cases {
		getenv := func(k string) string { return c.env[k] }
		if got := useTUI(c.o, c.rf, c.stdout, os.Stderr, getenv, c.isTTY); got != c.want {
			t.Errorf("%s: useTUI = %v, want %v", c.name, got, c.want)
		}
	}
}
