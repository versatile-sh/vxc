// Package adrref is the adrref rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: design-record ids and
// record-folder paths in Go comments and string literals.
package adrref

import (
	"bytes"
	"go/ast"
	"regexp"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/parser/scan"
)

// Name is the rule name used in findings and in rule selection.
const Name = "adr-ref"

const message = "design-record reference in code: state the behaviour, keep the record outside the repository"

var pattern = regexp.MustCompile(`(?i)(\badr[- ]?[0-9]+|(^|[^a-z0-9_])adrs?/)`)

// Rule reports design-record ids and record-folder paths in comments and string literals, tests included.
type Rule struct{}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file; generated files are skipped, and so is a file whose source has no "adr" at all.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs Check on the node store: every comment and string literal token, function bodies included.
func (Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	if !hasADR(t.Src) || t.Generated() {
		return true
	}
	for i, k := range t.Store.TokKind {
		if tok := uint32(i); (k == scan.Comment || k == scan.String) && matches(t.Text(tok)) {
			report(t.Tok(tok), message)
		}
	}
	return true
}

// Bodies asks for the bodies that hold a string literal with "adr" in it, the only text in a body the rule reads.
func (Rule) Bodies(f port.File) port.Need {
	if ast.IsGenerated(f.AST) {
		return port.Need{}
	}
	return port.Need{Literal: hasADR[[]byte]}
}

func matches(s []byte) bool {
	return hasADR(s) && pattern.Match(s)
}

func hasADR[T string | []byte](s T) bool {
	return hasADRAt(s, 'd') || hasADRAt(s, 'D')
}

func hasADRAt[T string | []byte](s T, d byte) bool {
	for i := 1; i+1 < len(s); i++ {
		j := indexByte(s[i:len(s)-1], d)
		if j < 0 {
			return false
		}
		i += j
		if s[i-1]|0x20 == 'a' && s[i+1]|0x20 == 'r' {
			return true
		}
	}
	return false
}

func indexByte[T string | []byte](s T, c byte) int {
	switch v := any(s).(type) {
	case string:
		return strings.IndexByte(v, c)
	case []byte:
		return bytes.IndexByte(v, c)
	}
	return -1
}
