package typed

import (
	"bytes"
	"crypto/sha256"
	"path/filepath"
	"slices"
	"strings"
)

var sourceMarks = map[string]string{
	"bodyclose":      "bodyclose:handled",
	"exhaustruct_v5": "exhaustruct:",
}

func (n *node) sourceView() []string {
	var marks [][]byte
	results := false
	for a := range n.g.report {
		if m, ok := sourceMarks[a.Name]; ok {
			marks = append(marks, []byte(m))
		}
		results = results || a.Name == resultNamesAnalyzer && !n.root
	}
	if len(marks) == 0 && !results {
		return nil
	}
	if n.immutable() {
		if m := n.pkg.Module; m != nil {
			return []string{m.Path, m.Version}
		}
		return nil
	}
	var view []string
	for _, name := range n.files() {
		src, err := n.readSource(name)
		if err != nil {
			return []string{string(n.key[:])}
		}
		if slices.ContainsFunc(marks, func(m []byte) bool { return bytes.Contains(src, m) }) {
			sum := sha256.Sum256(src)
			view = append(view, name, string(sum[:]))
		}
		if !results {
			continue
		}
		if f := n.resultNameFile(name); f != nil && len(f.cands) > 0 {
			return []string{string(n.key[:])}
		}
	}
	return view
}

func (n *node) citesDependency() bool {
	return slices.ContainsFunc(n.findings, func(f finding) bool {
		_, at, ok := strings.Cut(f.Message, `" also at `)
		return ok && filepath.Base(at) != at
	})
}
