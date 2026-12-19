package importpolicy

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
)

type nodeKind uint8

const (
	nLit nodeKind = iota
	nStar
	nSuper
	nAny
	nClass
	nAlt
)

type node struct {
	kind nodeKind
	lit  string
	set  []byteRange
	neg  bool
	alts []glob
}

type byteRange struct{ lo, hi rune }

type glob struct {
	nodes     []node
	prefix    string
	suffix    string
	fixedBoth bool
}

const maxCompiled = 1024

var (
	compiled sync.Map
	stored   atomic.Int64
)

func compile(pattern string) (*glob, error) {
	if g, ok := compiled.Load(pattern); ok {
		return g.(*glob), nil
	}
	g, _, err := parseGlob([]rune(pattern), 0, false)
	if err != nil {
		return nil, fmt.Errorf("%s could not be compiled: %w", pattern, err)
	}
	g.shape()
	if stored.Load() >= maxCompiled {
		return &g, nil
	}
	actual, loaded := compiled.LoadOrStore(pattern, &g)
	if !loaded {
		stored.Add(1)
	}
	return actual.(*glob), nil
}

func parseGlob(p []rune, i int, inAlt bool) (glob, int, error) {
	var g glob
	var lit strings.Builder
	flush := func() {
		if lit.Len() > 0 {
			g.nodes = append(g.nodes, node{kind: nLit, lit: lit.String()})
			lit.Reset()
		}
	}
	for i < len(p) {
		c := p[i]
		switch {
		case c == '\\':
			if i+1 == len(p) {
				return g, i, globError(p, len(p), "trailing backslash")
			}
			lit.WriteRune(p[i+1])
			i += 2
		case c == '*':
			flush()
			if i+1 < len(p) && p[i+1] == '*' {
				g.nodes = append(g.nodes, node{kind: nSuper})
				i += 2
				for i < len(p) && p[i] == '*' {
					i++
				}
			} else {
				g.nodes = append(g.nodes, node{kind: nStar})
				i++
			}
		case c == '?':
			flush()
			g.nodes = append(g.nodes, node{kind: nAny})
			i++
		case c == '[':
			n, next, err := parseClass(p, i)
			if err != nil {
				return g, i, err
			}
			flush()
			g.nodes = append(g.nodes, n)
			i = next
		case c == '{':
			flush()
			var alts []glob
			i++
			for {
				a, next, err := parseGlob(p, i, true)
				if err != nil {
					return g, i, err
				}
				alts = append(alts, a)
				i = next
				if p[i] == '}' {
					i++
					break
				}
				i++
			}
			g.nodes = append(g.nodes, node{kind: nAlt, alts: alts})
		case inAlt && (c == ',' || c == '}'):
			flush()
			return g, i, nil
		default:
			lit.WriteRune(c)
			i++
		}
	}
	if inAlt {
		return g, i, globError(p, i, "unclosed `{`")
	}
	flush()
	return g, i, nil
}

func globError(p []rune, end int, reason string) error {
	return fmt.Errorf("glob: syntax error at %d: %s", len(string(p[:end])), reason)
}

func parseClass(p []rune, i int) (node, int, error) {
	n := node{kind: nClass}
	j := i + 1
	if j < len(p) && p[j] == '!' {
		n.neg = true
		j++
	}
	if j < len(p) && p[j] == ']' {
		return n, i, globError(p, j+1, "could not parse range")
	}
	if j+1 < len(p) && p[j+1] == '-' {
		if j+3 >= len(p) {
			return n, i, globError(p, len(p), "unexpected end of input")
		}
		if p[j+3] != ']' {
			return n, i, globError(p, j+4, "expected close range character")
		}
		if p[j] > p[j+2] {
			return n, i, globError(p, j+4, "range hi character is less than lo")
		}
		n.set = []byteRange{{p[j], p[j+2]}}
		return n, j + 4, nil
	}
	for ; j < len(p); j++ {
		if p[j] == ']' {
			return n, j + 1, nil
		}
		n.set = append(n.set, byteRange{p[j], p[j]})
	}
	return n, i, globError(p, j, "unexpected end of input")
}

func (g *glob) shape() {
	n := g.nodes
	if len(n) == 3 && n[0].kind == nLit && n[1].kind == nSuper && n[2].kind == nLit {
		g.prefix, g.suffix, g.fixedBoth = n[0].lit, n[2].lit, true
	}
}

func (g *glob) match(s string) bool {
	if g.fixedBoth {
		return len(s) >= len(g.prefix)+len(g.suffix) && strings.HasPrefix(s, g.prefix) && strings.HasSuffix(s, g.suffix)
	}
	return matchNodes(g.nodes, s, func(rest string) bool { return rest == "" })
}

func matchNodes(nodes []node, s string, k func(string) bool) bool {
	if len(nodes) == 0 {
		return k(s)
	}
	n, rest := nodes[0], nodes[1:]
	switch n.kind {
	case nLit:
		return strings.HasPrefix(s, n.lit) && matchNodes(rest, s[len(n.lit):], k)
	case nAny:
		r, size := utf8.DecodeRuneInString(s)
		if size == 0 || r == '/' {
			return false
		}
		return matchNodes(rest, s[size:], k)
	case nClass:
		r, size := utf8.DecodeRuneInString(s)
		if size == 0 {
			return false
		}
		in := false
		for _, b := range n.set {
			if b.lo <= r && r <= b.hi {
				in = true
			}
		}
		if r == '/' || in == n.neg {
			return false
		}
		return matchNodes(rest, s[size:], k)
	case nStar:
		for i := 0; ; i++ {
			if matchNodes(rest, s[i:], k) {
				return true
			}
			if i >= len(s) || s[i] == '/' {
				return false
			}
		}
	case nSuper:
		for i := 0; i <= len(s); i++ {
			if matchNodes(rest, s[i:], k) {
				return true
			}
		}
		return false
	case nAlt:
		for _, a := range n.alts {
			if matchNodes(a.nodes, s, func(tail string) bool { return matchNodes(rest, tail, k) }) {
				return true
			}
		}
	}
	return false
}
