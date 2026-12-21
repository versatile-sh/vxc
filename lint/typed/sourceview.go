package typed

import (
	"bytes"
	"crypto/sha256"
	"slices"
)

var sourceMarks = map[string]string{
	"bodyclose":      "bodyclose:handled",
	"exhaustruct_v5": "exhaustruct:",
}

func (g *graph) sourceReaders() []string {
	g.readersOnce.Do(func() {
		for a := range g.report {
			if _, ok := sourceMarks[a.Name]; ok || a.Name == resultNamesAnalyzer {
				g.readers = append(g.readers, a.Name)
			}
		}
		slices.Sort(g.readers)
	})
	return g.readers
}

func (n *node) sourceView() []string {
	if n.immutable() {
		if n.pkg.Standard {
			return nil
		}
		return append([]string{n.pkg.Dir}, n.files()...)
	}
	var marks [][]byte
	results := false
	for _, a := range n.g.sourceReaders() {
		if m, ok := sourceMarks[a]; ok {
			marks = append(marks, []byte(m))
		} else {
			results = !n.root
		}
	}
	if len(marks) == 0 && !results {
		return nil
	}
	if n.g.opts.overlay != nil {
		return append(n.diskView(), string(n.key[:]))
	}
	var view []string
	for _, name := range n.files() {
		src, err := n.readSource(name)
		if err != nil {
			return []string{string(n.key[:])}
		}
		if bytes.IndexByte(src, '\r') >= 0 {
			src = bytes.ReplaceAll(src, []byte("\r"), nil)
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

func (n *node) diskView() []string {
	var view []string
	for _, name := range n.files() {
		sum, err := n.g.extraFileSum(name)
		if err != nil {
			view = append(view, name, err.Error())
			continue
		}
		view = append(view, name, string(sum[:]))
	}
	return view
}
