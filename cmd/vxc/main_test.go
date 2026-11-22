package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"no command prints usage", nil, 2, "", "Usage:"},
		{"an unknown command prints usage", []string{"build"}, 2, "", `unknown command "build"`},
		{"version prints the module version", []string{"version"}, 0, "vxc ", ""},
		{"help prints usage", []string{"help"}, 0, "vxc lint", ""},
		{"lint -h reaches vxlint", []string{"lint", "-h"}, 0, "", "usage: vxlint"},
		{"fmt -h reaches vxfmt", []string{"fmt", "-h"}, -1, "", "vxfmt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(c.args, strings.NewReader(""), &out, &errOut)
			if c.code >= 0 && code != c.code {
				t.Fatalf("exit %d, want %d; stderr %q", code, c.code, errOut.String())
			}
			if !strings.Contains(out.String(), c.stdout) || !strings.Contains(errOut.String(), c.stderr) {
				t.Fatalf("stdout %q, stderr %q", out.String(), errOut.String())
			}
		})
	}
}
