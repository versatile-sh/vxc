package telemetry

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// JUnitSchema is the version tag the JUnit document carries as the vxtest.schema property of its testsuites element.
const JUnitSchema = "vxtest.junit/v1"

type junitSuites struct {
	XMLName  xml.Name     `xml:"testsuites"`
	Name     string       `xml:"name,attr"`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Skipped  int          `xml:"skipped,attr"`
	Time     string       `xml:"time,attr"`
	Props    []junitProp  `xml:"properties>property"`
	Suites   []junitSuite `xml:"testsuite"`
}

type junitSuite struct {
	Name      string      `xml:"name,attr"`
	Tests     int         `xml:"tests,attr"`
	Failures  int         `xml:"failures,attr"`
	Errors    int         `xml:"errors,attr"`
	Skipped   int         `xml:"skipped,attr"`
	Time      string      `xml:"time,attr"`
	Timestamp string      `xml:"timestamp,attr"`
	Props     []junitProp `xml:"properties>property"`
	Cases     []junitCase `xml:"testcase"`
}

type junitProp struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type junitCase struct {
	Class   string        `xml:"classname,attr"`
	Name    string        `xml:"name,attr"`
	Time    string        `xml:"time,attr"`
	Failure *junitFailure `xml:"failure"`
	Skipped *junitSkipped `xml:"skipped"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Body    string `xml:",chardata"`
}

type junitSkipped struct {
	Message string `xml:"message,attr,omitempty"`
}

// JUnit encodes the run as JUnit XML: a testsuite per package with tests and a testcase per test, which the GitHub,
// GitLab and Jenkins test-report parsers read.
func (r *Run) JUnit() ([]byte, error) {
	root := junitSuites{Name: "vxtest", Time: seconds(r.WallS), Props: []junitProp{{"vxtest.schema", JUnitSchema}}}
	stamp := r.Started.UTC().Format("2006-01-02T15:04:05")
	for _, p := range r.Packages {
		if p.Outcome == NoTests {
			continue
		}
		s := junitSuite{Name: p.Name, Time: seconds(p.Elapsed), Timestamp: stamp}
		s.Props = []junitProp{{"cached", strconv.FormatBool(p.Cached)}}
		if p.Because != nil {
			s.Props = append(s.Props, junitProp{"selected.class", p.Because.Class}, junitProp{"selected.file", p.Because.File})
		}
		if r.GoVersion != "" {
			s.Props = append(s.Props, junitProp{"go.version", r.GoVersion})
		}
		if r.Shard != "" {
			s.Props = append(s.Props, junitProp{"shard", r.Shard})
		}
		failedTest := false
		for _, t := range p.Tests {
			c := junitCase{Class: p.Name, Name: t.Name, Time: seconds(t.Elapsed)}
			switch t.Outcome {
			case Fail:
				failedTest = true
				c.Failure = &junitFailure{Message: firstLine(t.Output, "FAIL"), Type: "Failure", Body: clean(t.Output)}
				s.Failures++
			case Skip:
				c.Skipped = &junitSkipped{Message: firstLine(t.Output, "")}
				s.Skipped++
			}
			s.Cases = append(s.Cases, c)
		}
		if p.Outcome == Fail && !failedTest {
			s.Cases = append(s.Cases, junitCase{Class: p.Name, Name: "[package]", Time: seconds(p.Elapsed),
				Failure: &junitFailure{Message: firstLine(p.Output, "package failed"), Type: "Failure", Body: clean(p.Output)}})
			s.Failures++
		}
		s.Tests = len(s.Cases)
		root.Tests += s.Tests
		root.Failures += s.Failures
		root.Skipped += s.Skipped
		root.Suites = append(root.Suites, s)
	}
	raw, err := xml.MarshalIndent(root, "", " ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(raw, '\n')...), nil
}

func seconds(s float64) string { return strconv.FormatFloat(s, 'f', 3, 64) }

func firstLine(out, fallback string) string {
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "=== ") && !strings.HasPrefix(l, "--- ") {
			return clean(l)
		}
	}
	return fallback
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r != 0xFFFE && r != 0xFFFF && (r < 0xD800 || r > 0xDFFF) {
			return r
		}
		return -1
	}, s)
}
