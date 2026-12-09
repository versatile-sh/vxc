package app

import (
	"encoding/xml"
	"strconv"
	"strings"
)

type junitSuites struct {
	XMLName  xml.Name     `xml:"testsuites"`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Errors   int          `xml:"errors,attr"`
	Skipped  int          `xml:"skipped,attr"`
	Time     string       `xml:"time,attr"`
	Suites   []junitSuite `xml:"testsuite"`
}

type junitSuite struct {
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Errors   int         `xml:"errors,attr"`
	Skipped  int         `xml:"skipped,attr"`
	Time     string      `xml:"time,attr"`
	Cases    []junitCase `xml:"testcase"`
}

type junitCase struct {
	Classname string        `xml:"classname,attr"`
	Name      string        `xml:"name,attr"`
	Time      string        `xml:"time,attr"`
	Failure   *junitProblem `xml:"failure,omitempty"`
	Error     *junitProblem `xml:"error,omitempty"`
	Skipped   *junitSkip    `xml:"skipped,omitempty"`
}

type junitProblem struct {
	Message string `xml:"message,attr"`
	Body    string `xml:",chardata"`
}

type junitSkip struct {
	Message string `xml:"message,attr,omitempty"`
}

func seconds(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }

func junitXML(pkgs []ciPackage) []byte {
	all := junitSuites{Suites: []junitSuite{}}
	var total float64
	for _, pkg := range pkgs {
		s := junitSuite{Name: pkg.path, Time: seconds(pkg.elapsed), Cases: []junitCase{}}
		total += pkg.elapsed
		for _, tc := range pkg.cases {
			jc := junitCase{Classname: pkg.path, Name: tc.name, Time: seconds(tc.elapsed)}
			switch {
			case tc.status == "fail" && tc.build:
				jc.Error = &junitProblem{Message: "build failed", Body: tc.output}
				s.Errors++
			case tc.status == "fail":
				jc.Failure = &junitProblem{Message: "failed", Body: tc.output}
				s.Failures++
			case tc.status == "skip":
				jc.Skipped = &junitSkip{Message: strings.TrimSpace(firstLines(tc.output, 1))}
				s.Skipped++
			}
			s.Tests++
			s.Cases = append(s.Cases, jc)
		}
		all.Tests += s.Tests
		all.Failures += s.Failures
		all.Errors += s.Errors
		all.Skipped += s.Skipped
		all.Suites = append(all.Suites, s)
	}
	all.Time = seconds(total)
	out, err := xml.MarshalIndent(all, "", "  ")
	if err != nil {
		return nil
	}
	return append([]byte(xml.Header), append(out, '\n')...)
}
