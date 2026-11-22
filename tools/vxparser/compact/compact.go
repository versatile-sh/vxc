// Package compact is a sketch of an index-based outline of a Go file built from the token arrays of lint/golang/scan:
// one node per top-level declaration and per spec, held in slices a worker reuses, with no heap object per node.
package compact

import "github.com/versatile-sh/vxc/lint/golang/scan"

// Kind is the kind of a node.
type Kind uint8

// The node kinds: a declaration keyword, or a spec inside a grouped declaration.
const (
	Import Kind = iota
	Const
	Var
	Type
	Func
	Spec
)

// Node is a declaration or a spec as token indexes; expressions and types stay token spans, not nodes.
type Node struct {
	Kind   Kind
	Prev   uint32
	First  uint32
	Last   uint32
	Name   uint32
	Body   uint32
	Parent uint32
}

// Tree is the outline of one file; Build reuses its slices.
type Tree struct {
	Nodes []Node
}

var keyword = map[scan.Kind]Kind{scan.Import: Import, scan.Const: Const, scan.Var: Var, scan.Type: Type, scan.Func: Func}

// Build replaces t with the outline of the tokens of sc; it is false when the brackets do not balance.
func (t *Tree) Build(sc *scan.Scanner) bool {
	t.Nodes = t.Nodes[:0]
	kinds := sc.Kinds()
	prev := 0
	for i := 0; i < len(kinds); i++ {
		k := kinds[i]
		switch {
		case k == scan.Comment:
			continue
		case k == scan.EOF:
			return true
		case k == scan.Semicolon || k == scan.AutoSemi:
			prev = i
			continue
		}
		kind, ok := keyword[k]
		if !ok {
			end := skip(kinds, i)
			if end < 0 {
				return false
			}
			i, prev = end, semi(kinds, end, prev)
			continue
		}
		end := t.decl(kinds, kind, prev, i)
		if end < 0 {
			return false
		}
		i, prev = end, semi(kinds, end, prev)
	}
	return true
}

func (t *Tree) decl(kinds []scan.Kind, kind Kind, prev, i int) int {
	n := len(t.Nodes)
	t.Nodes = append(t.Nodes, Node{Kind: kind, Prev: uint32(prev), First: uint32(i)})
	j := next(kinds, i)
	if kind == Func {
		if kinds[j] == scan.Lparen {
			if j = close(kinds, j); j < 0 {
				return -1
			}
			j = next(kinds, j)
		}
		t.Nodes[n].Name = uint32(j)
		end, body := funcEnd(kinds, j)
		if end < 0 {
			return -1
		}
		t.Nodes[n].Last, t.Nodes[n].Body = uint32(end), uint32(body)
		return end
	}
	if kinds[j] != scan.Lparen {
		t.Nodes[n].Name = uint32(j)
		end := skip(kinds, j)
		t.Nodes[n].Last = uint32(max(end, 0))
		return end
	}
	start := next(kinds, j)
	for s := start; s < len(kinds); {
		switch kinds[s] {
		case scan.Rparen:
			t.Nodes[n].Last = uint32(s)
			return s
		case scan.Comment, scan.Semicolon, scan.AutoSemi:
			s++
			continue
		case scan.EOF:
			return -1
		}
		end := skip(kinds, s)
		if end < 0 {
			return -1
		}
		t.Nodes = append(t.Nodes, Node{Kind: Spec, First: uint32(s), Last: uint32(end), Name: uint32(s), Parent: uint32(n)})
		s = end + 1
	}
	return -1
}

func semi(kinds []scan.Kind, i, prev int) int {
	if kinds[i] == scan.Semicolon || kinds[i] == scan.AutoSemi {
		return i
	}
	return prev
}

func next(kinds []scan.Kind, i int) int {
	for i++; i < len(kinds)-1 && kinds[i] == scan.Comment; i++ {
	}
	return i
}

func close(kinds []scan.Kind, open int) int {
	depth := 0
	for j := open; j < len(kinds); j++ {
		switch kinds[j] {
		case scan.Lparen, scan.Lbrack, scan.Lbrace:
			depth++
		case scan.Rparen, scan.Rbrack, scan.Rbrace:
			if depth--; depth == 0 {
				return j
			}
		}
	}
	return -1
}

func skip(kinds []scan.Kind, i int) int {
	depth := 0
	for j := i; j < len(kinds); j++ {
		switch kinds[j] {
		case scan.Lparen, scan.Lbrack, scan.Lbrace:
			depth++
		case scan.Rparen, scan.Rbrack, scan.Rbrace:
			if depth == 0 {
				return j - 1
			}
			depth--
		case scan.Semicolon, scan.AutoSemi:
			if depth == 0 {
				return j
			}
		case scan.EOF:
			return j - 1
		}
	}
	return -1
}

func funcEnd(kinds []scan.Kind, i int) (end, body int) {
	depth := 0
	for j := i; j < len(kinds); j++ {
		switch kinds[j] {
		case scan.Lparen, scan.Lbrack:
			depth++
		case scan.Rparen, scan.Rbrack, scan.Rbrace:
			depth--
		case scan.Lbrace:
			if depth > 0 || typeBrace(kinds, j) {
				depth++
				continue
			}
			if end = close(kinds, j); end < 0 {
				return -1, 0
			}
			return next(kinds, end), j
		case scan.Semicolon, scan.AutoSemi:
			if depth == 0 {
				return j, 0
			}
		case scan.EOF:
			return -1, 0
		}
	}
	return -1, 0
}

func typeBrace(kinds []scan.Kind, j int) bool {
	for j--; j > 0; j-- {
		if kinds[j] != scan.Comment {
			return kinds[j] == scan.Struct || kinds[j] == scan.Interface
		}
	}
	return false
}
