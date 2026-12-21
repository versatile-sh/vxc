// Package output renders findings as text, JSON, SARIF 2.1.0 or GitHub Actions annotations.
package output

import (
	"bufio"
	"bytes"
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

// Write renders the findings, already sorted, in the named format, with no rule metadata.
func Write(w io.Writer, format string, findings []port.Finding) error {
	return WriteWith(w, format, findings, Meta{})
}

// Meta is what a format may add to the findings: the tool version, each rule's metadata, and a reader of the
// linted files so SARIF results carry GitHub's line fingerprints, and the linter name GitHub annotations show for a rule. The zero value adds nothing.
type Meta struct {
	Version  string
	Rules    map[string]Rule
	ReadFile func(path string) ([]byte, error)
	Linter   func(rule string) string
}

// Rule describes one rule for formats that carry rule metadata: a one-sentence summary, a help page, the level
// it has with no configuration (error, warning or none) and its category.
type Rule struct {
	Summary  string
	HelpURI  string
	Level    string
	Category string
}

// WriteWith renders the findings, already sorted, in the named format with the metadata in meta.
func WriteWith(w io.Writer, format string, findings []port.Finding, meta Meta) error {
	switch format {
	case "text":
		return text(w, findings)
	case "json":
		return jsonArray(w, findings)
	case "sarif":
		return sarif(w, findings, meta)
	case "github":
		return github(w, findings, meta.Linter)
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

func jsonArray(w io.Writer, findings []port.Finding) error {
	bw := bufio.NewWriterSize(w, 64<<10)
	if len(findings) == 0 {
		_, _ = bw.WriteString("[]\n")
		return bw.Flush()
	}
	var b []byte
	for i := range findings {
		f := &findings[i]
		b = append(b[:0], ",\n  {\n    \"file\": "...)
		if i == 0 {
			b = append(b[:0], "[\n  {\n    \"file\": "...)
		}
		b = appendJSONString(b, f.Pos.Filename)
		b = strconv.AppendInt(append(b, ",\n    \"line\": "...), int64(f.Pos.Line), 10)
		b = strconv.AppendInt(append(b, ",\n    \"col\": "...), int64(f.Pos.Column), 10)
		b = appendJSONString(append(b, ",\n    \"rule\": "...), f.Rule)
		b = appendJSONString(append(b, ",\n    \"severity\": "...), f.Severity.String())
		b = appendJSONString(append(b, ",\n    \"message\": "...), f.Message)
		b = append(b, "\n  }"...)
		if _, err := bw.Write(b); err != nil {
			return err
		}
	}
	_, _ = bw.WriteString("\n]\n")
	return bw.Flush()
}

func appendJSONString(b []byte, s string) []byte {
	for i := range len(s) {
		if c := s[i]; c < ' ' || c > '~' || c == '"' || c == '\\' || c == '<' || c == '>' || c == '&' {
			quoted, _ := json.Marshal(s)
			return append(b, quoted...)
		}
	}
	return append(append(append(b, '"'), s...), '"')
}

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool  `json:"tool"`
	Results []struct{} `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name            string      `json:"name"`
	Version         string      `json:"version,omitempty"`
	SemanticVersion string      `json:"semanticVersion,omitempty"`
	InformationURI  string      `json:"informationUri"`
	Rules           []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID                   string           `json:"id"`
	ShortDescription     *sarifText       `json:"shortDescription,omitempty"`
	HelpURI              string           `json:"helpUri,omitempty"`
	DefaultConfiguration *sarifRuleConfig `json:"defaultConfiguration,omitempty"`
	Properties           *sarifRuleProps  `json:"properties,omitempty"`
}

type sarifRuleConfig struct {
	Level string `json:"level"`
}

type sarifRuleProps struct {
	Tags []string `json:"tags"`
}

type sarifText struct {
	Text string `json:"text"`
}

func sarif(w io.Writer, findings []port.Finding, meta Meta) error {
	var ids []string
	for _, f := range findings {
		if !slices.Contains(ids, f.Rule) {
			ids = append(ids, f.Rule)
		}
	}
	slices.Sort(ids)
	rules := make([]sarifRule, len(ids))
	for i, id := range ids {
		rules[i] = meta.sarifRule(id)
	}
	log := sarifLog{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs:    []sarifRun{{Tool: sarifTool{sarifDriver{Name: "vxlint", Version: meta.Version, SemanticVersion: semantic(meta.Version), InformationURI: "https://github.com/versatile-sh/vxc", Rules: rules}}, Results: []struct{}{}}},
	}
	var doc bytes.Buffer
	enc := json.NewEncoder(&doc)
	enc.SetIndent("", "  ")
	if err := enc.Encode(log); err != nil {
		return err
	}
	bw := bufio.NewWriterSize(w, 64<<10)
	at := bytes.LastIndex(doc.Bytes(), []byte("[]")) + 1
	_, _ = bw.Write(doc.Bytes()[:at])
	if err := sarifResults(bw, findings, ids, meta.ReadFile); err != nil {
		return err
	}
	_, _ = bw.Write(doc.Bytes()[at:])
	return bw.Flush()
}

func sarifResults(bw *bufio.Writer, findings []port.Finding, ids []string, read func(string) ([]byte, error)) error {
	hashes := lineHashCache{read: read}
	var b, uri []byte
	file := ""
	for i := range findings {
		f := &findings[i]
		if i == 0 || f.Pos.Filename != file {
			file = f.Pos.Filename
			uri = appendJSONString(uri[:0], (&url.URL{Path: filepath.ToSlash(file)}).String())
		}
		b = b[:0]
		if i > 0 {
			b = append(b, ',')
		}
		b = appendJSONString(append(b, "\n        {\n          \"ruleId\": "...), f.Rule)
		b = strconv.AppendInt(append(b, ",\n          \"ruleIndex\": "...), int64(slices.Index(ids, f.Rule)), 10)
		b = appendJSONString(append(b, ",\n          \"level\": "...), f.Severity.String())
		b = appendJSONString(append(b, ",\n          \"message\": {\n            \"text\": "...), f.Message)
		b = append(b, "\n          },\n          \"locations\": [\n            {\n              \"physicalLocation\": {\n                \"artifactLocation\": {\n                  \"uri\": "...)
		b = append(b, uri...)
		b = strconv.AppendInt(append(b, "\n                },\n                \"region\": {\n                  \"startLine\": "...), int64(max(f.Pos.Line, 1)), 10)
		b = strconv.AppendInt(append(b, ",\n                  \"startColumn\": "...), int64(max(f.Pos.Column, 1)), 10)
		b = append(b, "\n                }\n              }\n            }\n          ]"...)
		if h, ok := hashes.at(file, max(f.Pos.Line, 1)); ok {
			b = append(b, ",\n          \"partialFingerprints\": {\n            \"primaryLocationLineHash\": \""...)
			b = append(h.append(b), "\"\n          }"...)
		}
		b = append(b, "\n        }"...)
		if _, err := bw.Write(b); err != nil {
			return err
		}
	}
	if len(findings) > 0 {
		_, _ = bw.WriteString("\n      ")
	}
	return nil
}

func (m Meta) sarifRule(id string) sarifRule {
	r := sarifRule{ID: id}
	info, ok := m.Rules[id]
	if !ok {
		return r
	}
	if info.Summary != "" {
		r.ShortDescription = &sarifText{info.Summary}
	}
	r.HelpURI = info.HelpURI
	if info.Level != "" {
		r.DefaultConfiguration = &sarifRuleConfig{info.Level}
	}
	if info.Category != "" {
		r.Properties = &sarifRuleProps{[]string{info.Category}}
	}
	return r
}

func semantic(version string) string {
	v, ok := strings.CutPrefix(version, "v")
	if !ok || strings.ContainsAny(v, " ()") {
		return ""
	}
	return v
}

type lineHashCache struct {
	read  func(string) ([]byte, error)
	files map[string][]lineHash
}

func (c *lineHashCache) at(file string, line int) (lineHash, bool) {
	if c.read == nil {
		return lineHash{}, false
	}
	hashes, seen := c.files[file]
	if !seen {
		if src, err := c.read(file); err == nil {
			hashes = hashLines(src)
		}
		if c.files == nil {
			c.files = map[string][]lineHash{}
		}
		c.files[file] = hashes
	}
	if line > len(hashes) {
		return lineHash{}, false
	}
	return hashes[line-1], true
}

var (
	messageEscape  = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	propertyEscape = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
)

func github(w io.Writer, findings []port.Finding, linter func(rule string) string) error {
	for _, f := range findings {
		title := f.Rule
		if linter != nil {
			title = linter(title)
		}
		_, err := fmt.Fprintf(w, "::%s file=%s,line=%d,col=%d,title=%s::%s\n", f.Severity, propertyEscape.Replace(filepath.ToSlash(f.Pos.Filename)), f.Pos.Line, f.Pos.Column, propertyEscape.Replace(title), messageEscape.Replace(f.Message))
		if err != nil {
			return err
		}
	}
	return nil
}
