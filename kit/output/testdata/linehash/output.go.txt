// Package output renders findings as text, JSON, SARIF 2.1.0 or GitHub Actions annotations.
package output

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/token"
	"io"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
)

// Formats lists the accepted -format values.
var Formats = []string{"text", "json", "sarif", "github"}

// Write renders the findings, already sorted, in the named format.
func Write(w io.Writer, format string, findings []port.Finding) error {
	switch format {
	case "text":
		return text(w, findings)
	case "json":
		return jsonArray(w, findings)
	case "sarif":
		return sarif(w, findings)
	case "github":
		return github(w, findings)
	}
	return fmt.Errorf("unknown format %q; known formats: %s", format, strings.Join(Formats, ", "))
}

func text(w io.Writer, findings []port.Finding) error {
	bw := bufio.NewWriterSize(w, 64<<10)
	var line []byte
	for _, f := range findings {
		line = appendPosition(line[:0], f.Pos)
		line = append(line, ": "...)
		if f.Severity == port.Warn {
			line = append(line, "warning: "...)
		}
		line = append(append(line, f.Message...), '\n')
		if _, err := bw.Write(line); err != nil {
			return err
		}
	}
	return bw.Flush()
}

func appendPosition(b []byte, pos token.Position) []byte {
	start := len(b)
	b = append(b, pos.Filename...)
	if pos.IsValid() {
		if pos.Filename != "" {
			b = append(b, ':')
		}
		b = strconv.AppendInt(b, int64(pos.Line), 10)
		if pos.Column != 0 {
			b = append(b, ':')
			b = strconv.AppendInt(b, int64(pos.Column), 10)
		}
	}
	if len(b) == start {
		b = append(b, '-')
	}
	return b
}

type jsonFinding struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

func jsonArray(w io.Writer, findings []port.Finding) error {
	out := make([]jsonFinding, len(findings))
	for i, f := range findings {
		out[i] = jsonFinding{f.Pos.Filename, f.Pos.Line, f.Pos.Column, f.Rule, f.Severity.String(), f.Message}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID string `json:"id"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifText       `json:"message"`
	Locations []sarifLocation `json:"locations"`
}

type sarifText struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	Physical sarifPhysical `json:"physicalLocation"`
}

type sarifPhysical struct {
	Artifact sarifArtifact `json:"artifactLocation"`
	Region   sarifRegion   `json:"region"`
}

type sarifArtifact struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn"`
}

func sarif(w io.Writer, findings []port.Finding) error {
	var ids []string
	results := make([]sarifResult, len(findings))
	for i, f := range findings {
		if !slices.Contains(ids, f.Rule) {
			ids = append(ids, f.Rule)
		}
		uri := (&url.URL{Path: filepath.ToSlash(f.Pos.Filename)}).String()
		results[i] = sarifResult{f.Rule, f.Severity.String(), sarifText{f.Message}, []sarifLocation{{sarifPhysical{sarifArtifact{uri}, sarifRegion{max(f.Pos.Line, 1), max(f.Pos.Column, 1)}}}}}
	}
	slices.Sort(ids)
	rules := make([]sarifRule, len(ids))
	for i, id := range ids {
		rules[i] = sarifRule{id}
	}
	log := sarifLog{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs:    []sarifRun{{Tool: sarifTool{sarifDriver{"vxlint", "https://github.com/versatile-sh/vxc", rules}}, Results: results}},
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(log)
}

var (
	messageEscape  = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	propertyEscape = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
)

func github(w io.Writer, findings []port.Finding) error {
	for _, f := range findings {
		_, err := fmt.Fprintf(w, "::%s file=%s,line=%d,col=%d,title=%s::%s\n", f.Severity, propertyEscape.Replace(filepath.ToSlash(f.Pos.Filename)), f.Pos.Line, f.Pos.Column, propertyEscape.Replace(f.Rule), messageEscape.Replace(f.Message))
		if err != nil {
			return err
		}
	}
	return nil
}
