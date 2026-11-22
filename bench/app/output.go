package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/bench/measure"
)

const formatTestJSON = "go-test-json"

// OutputSpec declares how a tool's output becomes the work it did: its raw lines (the default), the test-result set of go test -json
// (format go-test-json), or the lines matching Keep reduced to the capture groups of Extract.
type OutputSpec struct {
	Format   string `json:"format"`
	Keep     string `json:"keep"`
	Extract  string `json:"extract"`
	Equality string `json:"equality"`
}

func (o OutputSpec) validate() error {
	if o.Format != "" && o.Format != formatTestJSON {
		return fmt.Errorf("output.format %q is not %q", o.Format, formatTestJSON)
	}
	if o.Equality != "" && (o.Equality != "subset" || o.Format != formatTestJSON) {
		return fmt.Errorf("output.equality %q needs format %q and is \"subset\"", o.Equality, formatTestJSON)
	}
	for _, expr := range []string{o.Keep, o.Extract} {
		if _, err := regexp.Compile(expr); err != nil {
			return fmt.Errorf("output pattern: %w", err)
		}
	}
	return nil
}

func (o OutputSpec) work(output []byte, dir string, exit int) measure.Work {
	if o.Format == formatTestJSON {
		return linesWork(testResults(output), exit)
	}
	text := strings.ReplaceAll(string(output), dir+string(filepath.Separator), "")
	if text == "" {
		return linesWork(nil, exit)
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	return linesWork(o.reduce(lines), exit)
}

func (o OutputSpec) reduce(lines []string) []string {
	if o.Keep == "" && o.Extract == "" {
		return lines
	}
	keep, extract := regexp.MustCompile(o.Keep), regexp.MustCompile(o.Extract)
	var out []string
	for _, l := range lines {
		if o.Keep != "" && !keep.MatchString(l) {
			continue
		}
		if o.Extract == "" {
			out = append(out, l)
		} else if m := extract.FindStringSubmatch(l); m != nil {
			out = append(out, strings.Join(m[1:], ":"))
		}
	}
	return out
}

func testResults(output []byte) []string {
	var out []string
	for _, l := range bytes.Split(output, []byte("\n")) {
		var e struct{ Action, Package, Test string }
		if json.Unmarshal(l, &e) != nil || e.Package == "" || !slices.Contains([]string{"pass", "fail", "skip"}, e.Action) {
			continue
		}
		out = append(out, e.Package+"\t"+e.Test+"\t"+e.Action)
	}
	return out
}

func linesWork(lines []string, exit int) measure.Work {
	slices.Sort(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return measure.Work{Exit: exit, OutputLines: len(lines), OutputSHA256: hex.EncodeToString(sum[:])}
}

// subsetOf compares a test-result set with its baseline full run: ran lines absent from the baseline are mismatches and
// baseline packages that failed without any line in the set are missed failures.
func subsetOf(ran, full []string, against string) *measure.Equality {
	inFull := map[string]bool{}
	for _, l := range full {
		inFull[l] = true
	}
	pkgs := map[string]bool{}
	eq := &measure.Equality{Mode: "subset", Against: against, Ran: len(ran)}
	for _, l := range ran {
		pkgs[strings.SplitN(l, "\t", 2)[0]] = true
		if !inFull[l] {
			eq.Mismatched++
		}
	}
	for _, l := range full {
		f := strings.Split(l, "\t")
		if len(f) == 3 && f[1] == "" && f[2] == "fail" && !pkgs[f[0]] {
			eq.MissedPackages = append(eq.MissedPackages, f[0])
		}
	}
	slices.Sort(eq.MissedPackages)
	eq.Missed, eq.Subset = len(eq.MissedPackages), eq.Mismatched == 0
	return eq
}
