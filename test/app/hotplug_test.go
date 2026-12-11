package app

import (
	"os/exec"
	"regexp"
	"slices"
	"testing"
)

func splitFor(args ...string) (own, goFlags, patterns []string) {
	var o options
	var cf configFlags
	return splitArgs(flagSet(&o, &cf, nil), args)
}

func TestSplitArgsReadsGoTestsCommandLine(t *testing.T) {
	cases := []struct {
		name               string
		args               []string
		own, goFlags, pkgs []string
	}{
		{"go test flags and patterns, any order", []string{"-run", "X", "-race", "-count=1", "-v", "-timeout", "5m", "-tags", "foo", "./a", "./b"}, nil, []string{"-run", "X", "-race", "-count=1", "-v", "-timeout", "5m", "-tags", "foo"}, []string{"./a", "./b"}},
		{"flags after patterns", []string{"./...", "-run", "X", "-short"}, nil, []string{"-run", "X", "-short"}, []string{"./..."}},
		{"double dash still accepted", []string{"-since", "HEAD", "./a", "--", "-race", "-count=1"}, []string{"-since", "HEAD"}, []string{"-race", "-count=1"}, []string{"./a"}},
		{"double dash keeps patterns as go test arguments", []string{"--", "./a", "-v"}, nil, []string{"./a", "-v"}, nil},
		{"own flags mixed in", []string{"-all", "-run", "X", "-procs", "4", "-dry-run", "./..."}, []string{"-all", "-procs", "4", "-dry-run"}, []string{"-run", "X"}, []string{"./..."}},
		{"own bool does not eat the pattern", []string{"-all", "./a"}, []string{"-all"}, nil, []string{"./a"}},
		{"own flag with equals", []string{"--since=HEAD", "-count=1"}, []string{"--since=HEAD"}, []string{"-count=1"}, nil},
		{"go bool flag does not eat the pattern", []string{"-race", "./a"}, nil, []string{"-race"}, []string{"./a"}},
		{"unknown flag ends go test's list as go test does", []string{"-mystery=1", "./a"}, nil, []string{"-mystery=1", "./a"}, nil},
		{"unknown flag keeps the patterns before it", []string{"./a", "-mystery", "x", "./b"}, nil, []string{"-mystery", "x", "./b"}, []string{"./a"}},
		{"test binary flag", []string{"-test.run=X", "./a"}, nil, []string{"-test.run=X"}, []string{"./a"}},
		{"args ends parsing", []string{"./a", "-args", "-all", "x"}, nil, []string{"-args", "-all", "x"}, []string{"./a"}},
		{"vet off is vxtest's", []string{"-vet=off", "./a"}, []string{"-vet=off"}, nil, []string{"./a"}},
		{"vet auto with a separate value", []string{"-vet", "auto"}, []string{"-vet", "auto"}, nil, nil},
		{"vet analyzer list is go test's", []string{"-vet=atomic,printf", "-vet", "bools"}, nil, []string{"-vet=atomic,printf", "-vet", "bools"}, nil},
		{"trace is vxtest's before the double dash", []string{"-trace", "t.json", "--", "-trace", "x.out"}, []string{"-trace", "t.json"}, []string{"-trace", "x.out"}, nil},
		{"help is vxtest's", []string{"-h"}, []string{"-h"}, nil, nil},
		{"compile only", []string{"-c", "-o", "x.test", "./a"}, nil, []string{"-c", "-o", "x.test"}, []string{"./a"}},
	}
	for _, tc := range cases {
		own, goFlags, pkgs := splitFor(tc.args...)
		if !slices.Equal(own, tc.own) || !slices.Equal(goFlags, tc.goFlags) || !slices.Equal(pkgs, tc.pkgs) {
			t.Errorf("%s: own %q go %q patterns %q", tc.name, own, goFlags, pkgs)
		}
	}
}

func TestEveryOwnFlagNameIsKnownToTheSplitter(t *testing.T) {
	var o options
	var cf configFlags
	fs := flagSet(&o, &cf, nil)
	for _, name := range []string{"base", "since", "granularity", "all", "dry-run", "format", "explain", "outside", "cache", "remote", "no-cache", "memory", "cpus", "cpuset", "procs", "threads", "nice", "shard", "ignore", "config", "no-config", "explain-config", "trace", "vet", "no-tui"} {
		if fs.Lookup(name) == nil {
			t.Errorf("-%s is not a vxtest flag", name)
		}
		if _, clash := goTestFlag(name); clash && name != "vet" && name != "trace" {
			t.Errorf("-%s clashes with a go test flag and is not documented", name)
		}
	}
}

func TestTheGoTestFlagTableCoversGoHelp(t *testing.T) {
	name := regexp.MustCompile(`(?m)^\t-([A-Za-z]+)(?: |$)`)
	for _, topic := range []string{"testflag", "build"} {
		out, err := exec.Command("go", "help", topic).Output()
		if err != nil {
			t.Fatalf("go help %s: %v", topic, err)
		}
		for _, m := range name.FindAllStringSubmatch(string(out), -1) {
			if _, known := goTestFlagTakesValue[m[1]]; !known {
				t.Errorf("go help %s lists -%s, missing from goTestFlagTakesValue", topic, m[1])
			}
		}
	}
}
