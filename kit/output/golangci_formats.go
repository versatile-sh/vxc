package output

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/kit/port"
)

// GolangciIssue is one finding as the golangci-lint 2.15.0 printers see it: linter, text, severity, source lines,
// position with byte offset and line range; Source is the first of Sources, set by WriteGolangciFormat.
type GolangciIssue struct {
	Linter, Text, Severity, File, Source string
	Sources                              []string
	Line, Column, Offset                 int
	Lines                                port.LineRange
}

// GolangciFormats lists the output.formats names WriteGolangciFormat renders.
var GolangciFormats = []string{"checkstyle", "code-climate", "json", "junit-xml", "sarif", "tab", "teamcity"}

// GolangciFormatOptions are the printer options of one output.formats entry: Enabled names the linters that ran, for
// the json report; HideLinterName is tab's print-linter-name: false; Extended is junit-xml's extended: true.
type GolangciFormatOptions struct {
	Enabled                  []string
	HideLinterName, Extended bool
}

// WriteGolangciFormat renders the issues, already in order, in the named golangci-lint format.
func WriteGolangciFormat(w io.Writer, name string, issues []GolangciIssue, opts GolangciFormatOptions) error {
	issues = slices.Clone(issues)
	for k := range issues {
		issues[k].Source = firstSource(issues[k])
	}
	switch name {
	case "tab":
		return golangciTab(w, issues, !opts.HideLinterName)
	case "checkstyle":
		return golangciCheckstyle(w, issues)
	case "code-climate":
		return golangciCodeClimate(w, issues)
	case "json":
		return golangciJSON(w, issues, opts.Enabled)
	case "junit-xml":
		return golangciJUnit(w, issues, opts.Extended)
	case "sarif":
		return golangciSarif(w, issues)
	case "teamcity":
		return golangciTeamcity(w, issues)
	}
	return fmt.Errorf("unknown output format %q", name)
}

func issuePos(i GolangciIssue) string {
	if i.Column == 0 {
		return i.File + ":" + strconv.Itoa(i.Line)
	}
	return i.File + ":" + strconv.Itoa(i.Line) + ":" + strconv.Itoa(i.Column)
}

func golangciTab(w io.Writer, issues []GolangciIssue, linterName bool) error {
	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
	for _, i := range issues {
		if linterName {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", issuePos(i), i.Linter, i.Text)
		} else {
			fmt.Fprintf(tw, "%s\t%s\n", issuePos(i), i.Text)
		}
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

func byFile(issues []GolangciIssue) ([]string, map[string][]GolangciIssue) {
	groups := map[string][]GolangciIssue{}
	for _, i := range issues {
		groups[i.File] = append(groups[i.File], i)
	}
	return slices.Sorted(func(yield func(string) bool) {
		for f := range groups {
			if !yield(f) {
				return
			}
		}
	}), groups
}

func golangciCheckstyle(w io.Writer, issues []GolangciIssue) error {
	bw := bufio.NewWriter(w)
	fmt.Fprint(bw, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n\n<checkstyle version=\"5.0\">")
	files, groups := byFile(issues)
	if len(files) > 0 {
		fmt.Fprint(bw, "\n")
	}
	for _, f := range files {
		fmt.Fprintf(bw, "  <file name=\"%s\">\n", html.EscapeString(f))
		for _, i := range groups[f] {
			fmt.Fprintf(bw, "    <error column=\"%d\" line=\"%d\" message=\"%s\" severity=\"%s\" source=\"%s\"></error>\n",
				i.Column, i.Line, html.EscapeString(i.Text), sanitized(i.Severity, "error", "ignore", "info", "warning"), html.EscapeString(i.Linter))
		}
		fmt.Fprint(bw, "  </file>\n")
	}
	fmt.Fprint(bw, "</checkstyle>\n")
	return bw.Flush()
}

func sanitized(s, def string, allowed ...string) string {
	if s == def || slices.Contains(allowed, s) {
		return s
	}
	return def
}

type codeClimateIssue struct {
	Description string `json:"description"`
	CheckName   string `json:"check_name"`
	Severity    string `json:"severity"`
	Fingerprint string `json:"fingerprint"`
	Location    struct {
		Path  string `json:"path"`
		Lines struct {
			Begin int `json:"begin"`
		} `json:"lines"`
	} `json:"location"`
}

func golangciCodeClimate(w io.Writer, issues []GolangciIssue) error {
	out := make([]codeClimateIssue, 0, len(issues))
	for _, i := range issues {
		var c codeClimateIssue
		c.Description = i.Linter + ": " + i.Text
		c.CheckName = i.Linter
		c.Severity = sanitized(i.Severity, "critical", "info", "minor", "major", "blocker")
		c.Fingerprint = fmt.Sprintf("%X", md5.Sum([]byte(i.File+i.Text+i.Source)))
		c.Location.Path = i.File
		c.Location.Lines.Begin = i.Line
		out = append(out, c)
	}
	return json.NewEncoder(w).Encode(out)
}

type gcJSON struct {
	Issues []gcJSONIssue `json:"Issues"`
	Report gcJSONReport  `json:"Report"`
}

type gcJSONIssue struct {
	FromLinter           string       `json:"FromLinter"`
	Text                 string       `json:"Text"`
	Severity             string       `json:"Severity"`
	SourceLines          []string     `json:"SourceLines"`
	Pos                  gcJSONPos    `json:"Pos"`
	LineRange            *gcJSONRange `json:"LineRange,omitempty"`
	ExpectNoLint         bool         `json:"ExpectNoLint"`
	ExpectedNoLintLinter string       `json:"ExpectedNoLintLinter"`
}

type gcJSONPos struct {
	Filename string `json:"Filename"`
	Offset   int    `json:"Offset"`
	Line     int    `json:"Line"`
	Column   int    `json:"Column"`
}

type gcJSONRange struct {
	From int `json:"From"`
	To   int `json:"To"`
}

type gcJSONReport struct {
	Linters []gcJSONLinter `json:"Linters"`
}

type gcJSONLinter struct {
	Name    string `json:"Name"`
	Enabled bool   `json:"Enabled,omitempty"`
}

func firstSource(i GolangciIssue) string {
	if len(i.Sources) == 0 {
		return ""
	}
	return i.Sources[0]
}

func lineRange(i GolangciIssue) *gcJSONRange {
	if i.Lines.From == 0 {
		return nil
	}
	return &gcJSONRange{From: i.Lines.From, To: i.Lines.To}
}

func golangciJSON(w io.Writer, issues []GolangciIssue, enabled []string) error {
	doc := gcJSON{Issues: make([]gcJSONIssue, 0, len(issues))}
	for _, i := range issues {
		doc.Issues = append(doc.Issues, gcJSONIssue{
			FromLinter:  i.Linter,
			Text:        i.Text,
			Severity:    i.Severity,
			SourceLines: i.Sources,
			Pos:         gcJSONPos{Filename: i.File, Offset: i.Offset, Line: i.Line, Column: i.Column},
			LineRange:   lineRange(i),
		})
	}
	for _, n := range golangciLinters {
		doc.Report.Linters = append(doc.Report.Linters, gcJSONLinter{Name: n, Enabled: slices.Contains(enabled, n)})
	}
	return json.NewEncoder(w).Encode(doc)
}

func golangciJUnit(w io.Writer, issues []GolangciIssue, extended bool) error {
	bw := bufio.NewWriter(w)
	fmt.Fprint(bw, "<testsuites>")
	files, groups := byFile(issues)
	if len(files) > 0 {
		fmt.Fprint(bw, "\n")
	}
	for _, f := range files {
		g := groups[f]
		fmt.Fprintf(bw, "  <testsuite name=\"%s\" tests=\"%d\" errors=\"0\" failures=\"%d\">\n", html.EscapeString(f), len(g), len(g))
		for _, i := range g {
			pos := issuePos(i)
			fmt.Fprintf(bw, "    <testcase name=\"%s\" classname=\"%s\"%s>\n", html.EscapeString(i.Linter), html.EscapeString(pos), junitPlace(i, extended))
			fmt.Fprintf(bw, "      <failure message=\"%s\" type=\"%s\"><![CDATA[%s: %s\nCategory: %s\nFile: %s\nLine: %d\nDetails: %s]]></failure>\n",
				html.EscapeString(pos+": "+i.Text), html.EscapeString(i.Severity), i.Severity, i.Text, i.Linter, i.File, i.Line, strings.Join(i.Sources, "\n"))
			fmt.Fprint(bw, "    </testcase>\n")
		}
		fmt.Fprint(bw, "  </testsuite>\n")
	}
	fmt.Fprint(bw, "</testsuites>")
	return bw.Flush()
}

func junitPlace(i GolangciIssue, extended bool) string {
	var out string
	if extended && i.File != "" {
		out += fmt.Sprintf(" file=\"%s\"", html.EscapeString(i.File))
	}
	if extended && i.Line != 0 {
		out += fmt.Sprintf(" line=\"%d\"", i.Line)
	}
	return out
}

type gcSarifDoc struct {
	Version string       `json:"version"`
	Schema  string       `json:"$schema"`
	Runs    []gcSarifRun `json:"runs"`
}

type gcSarifRun struct {
	Tool    gcSarifTool  `json:"tool"`
	Results []gcSarifRes `json:"results"`
}

type gcSarifTool struct {
	Driver struct {
		Name string `json:"name"`
	} `json:"driver"`
}

type gcSarifRes struct {
	RuleID  string `json:"ruleId"`
	Level   string `json:"level"`
	Message struct {
		Text string `json:"text"`
	} `json:"message"`
	Locations []struct {
		PhysicalLocation struct {
			ArtifactLocation struct {
				URI   string `json:"uri"`
				Index int    `json:"index"`
			} `json:"artifactLocation"`
			Region struct {
				StartLine   int `json:"startLine"`
				StartColumn int `json:"startColumn"`
			} `json:"region"`
		} `json:"physicalLocation"`
	} `json:"locations"`
}

func golangciSarif(w io.Writer, issues []GolangciIssue) error {
	doc := gcSarifDoc{Version: "2.1.0", Schema: "https://schemastore.azurewebsites.net/schemas/json/sarif-2.1.0-rtm.6.json"}
	run := gcSarifRun{Results: make([]gcSarifRes, 0, len(issues))}
	run.Tool.Driver.Name = "golangci-lint"
	for _, i := range issues {
		var r gcSarifRes
		r.RuleID = i.Linter
		r.Level = sanitized(i.Severity, "error", "none", "note", "warning")
		r.Message.Text = i.Text
		loc := struct {
			PhysicalLocation struct {
				ArtifactLocation struct {
					URI   string `json:"uri"`
					Index int    `json:"index"`
				} `json:"artifactLocation"`
				Region struct {
					StartLine   int `json:"startLine"`
					StartColumn int `json:"startColumn"`
				} `json:"region"`
			} `json:"physicalLocation"`
		}{}
		loc.PhysicalLocation.ArtifactLocation.URI = i.File
		loc.PhysicalLocation.Region.StartLine = i.Line
		loc.PhysicalLocation.Region.StartColumn = max(i.Column, 1)
		r.Locations = append(r.Locations, loc)
		run.Results = append(run.Results, r)
	}
	doc.Runs = []gcSarifRun{run}
	return json.NewEncoder(w).Encode(doc)
}

var teamcityEscape = strings.NewReplacer("|", "||", "'", "|'", "\n", "|n", "\r", "|r", "[", "|[", "]", "|]")

const teamcityValueLimit = 4000

func teamcityValue(s string) string {
	var b strings.Builder
	n := 0
	for i := 0; i < len(s); {
		_, size := utf8.DecodeRuneInString(s[i:])
		unit := teamcityEscape.Replace(s[i : i+size])
		k := utf8.RuneCountInString(unit)
		if n+k > teamcityValueLimit {
			break
		}
		b.WriteString(unit)
		n += k
		i += size
	}
	return b.String()
}

func golangciTeamcity(w io.Writer, issues []GolangciIssue) error {
	bw := bufio.NewWriter(w)
	seen := map[string]bool{}
	for _, i := range issues {
		l := i.Linter
		if !seen[l] {
			seen[l] = true
			fmt.Fprintf(bw, "##teamcity[inspectionType id='%s' name='%s' description='%s' category='Golangci-lint reports']\n", l, l, teamcityEscape.Replace(l))
		}
		fmt.Fprintf(bw, "##teamcity[inspection typeId='%s' message='%s' file='%s' line='%d' SEVERITY='%s']\n",
			l, teamcityValue(i.Text), teamcityValue(i.File), i.Line, sanitized(strings.ToUpper(i.Severity), "ERROR", "INFO", "WARNING", "WEAK WARNING"))
	}
	return bw.Flush()
}
