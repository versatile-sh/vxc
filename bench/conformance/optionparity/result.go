package optionparity

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/bench/conformance"
)

// Members of a scenario archive that are not materialised: golangci-lint's result with the key removed, its config,
// and, under FmtDir of a result, each file golangci-lint fmt rewrote.
const (
	BaseFile   = "@base"
	BaseConfig = "@base.golangci.yml"
	FmtDir     = "/fmt/"
)

// Result is what a run printed, byte for byte: its exit code, its standard output and, for a formatter, the files it
// rewrote by path.
type Result struct {
	Exit   int
	Stdout string
	Stderr string
	Fmt    map[string]string
}

// Class is the conformance class of the result: clean, findings or errored.
func (o Result) Class() string {
	switch {
	case o.Exit == 0 && !strings.Contains(o.Stderr, "level=error"):
		return conformance.Clean
	case o.Exit == 1 && !strings.Contains(o.Stderr, "level=error"):
		return conformance.Findings
	}
	return conformance.Errored
}

var crashed = regexp.MustCompile(`(?m)(^|: )(panic: .*|fatal error: .*)$`)

// Crash is the first line of a panic or a fatal error that r printed on its standard error, including an analyzer panic vxlint recovered and
// reported, or "" when it printed none.
func Crash(r Result) string {
	if m := crashed.FindStringSubmatch(r.Stderr); m != nil {
		return m[2]
	}
	return ""
}

// Lines are the non-empty lines of the standard output.
func (o Result) Lines() []string {
	var out []string
	for l := range strings.SplitSeq(o.Stdout, "\n") {
		if l = strings.TrimRight(l, "\r"); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// Same reports whether two results are the same bytes: exit code, standard output and rewritten files.
func Same(a, b Result) bool {
	return a.Exit == b.Exit && a.Stdout == b.Stdout && maps.Equal(a.Fmt, b.Fmt)
}

// Diff describes how got differs from want.
func Diff(want, got Result) string {
	var b strings.Builder
	if want.Exit != got.Exit {
		fmt.Fprintf(&b, "exit: golangci-lint %d, vxlint %d\n", want.Exit, got.Exit)
	}
	if want.Stdout != got.Stdout {
		fmt.Fprintf(&b, "stdout:\n--- golangci-lint\n%s--- vxlint\n%s", want.Stdout, got.Stdout)
	}
	for _, f := range slices.Sorted(maps.Keys(union(want.Fmt, got.Fmt))) {
		if want.Fmt[f] != got.Fmt[f] {
			fmt.Fprintf(&b, "formatted %s:\n--- golangci-lint fmt\n%s--- vxfmt\n%s", f, want.Fmt[f], got.Fmt[f])
		}
	}
	return b.String()
}

func union(a, b map[string]string) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		out[k] = true
	}
	for k := range b {
		out[k] = true
	}
	return out
}

func encode(name string, o Result) []txtar.File {
	out := []txtar.File{{Name: name, Data: []byte("exit: " + strconv.Itoa(o.Exit) + "\n" + o.Stdout)}}
	for _, f := range slices.Sorted(maps.Keys(o.Fmt)) {
		out = append(out, txtar.File{Name: name + FmtDir + f, Data: []byte(o.Fmt[f])})
	}
	return out
}

func decode(name string, files []txtar.File) (Result, bool, error) {
	var o Result
	found := false
	for _, f := range files {
		switch {
		case f.Name == name:
			found = true
			head, rest, _ := strings.Cut(string(f.Data), "\n")
			code, ok := strings.CutPrefix(head, "exit: ")
			n, err := strconv.Atoi(code)
			if !ok || err != nil {
				return o, true, fmt.Errorf("%s does not start with an exit line", name)
			}
			o.Exit, o.Stdout = n, rest
		case strings.HasPrefix(f.Name, name+FmtDir):
			if o.Fmt == nil {
				o.Fmt = map[string]string{}
			}
			o.Fmt[strings.TrimPrefix(f.Name, name+FmtDir)] = string(f.Data)
		}
	}
	return o, found, nil
}

func exact(o Result) error {
	if o.Stdout != "" && !strings.HasSuffix(o.Stdout, "\n") {
		return fmt.Errorf("the output does not end with a newline, which an archive cannot keep: %q", o.Stdout)
	}
	for f, c := range o.Fmt {
		if c != "" && !strings.HasSuffix(c, "\n") {
			return fmt.Errorf("%s does not end with a newline once formatted, which an archive cannot keep", f)
		}
	}
	return nil
}

func member(name string) bool {
	return strings.HasPrefix(name, "@")
}
