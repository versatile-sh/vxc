// Package ast is vxc_parser's node store: one File per source file, holding its tokens, line starts, nodes, lists,
// names and comment groups in flat, pointer-free slices that a parser reuses from file to file.
package ast

import (
	"bytes"
	"go/token"
	"path/filepath"

	"github.com/versatile-sh/vxc/parser/internal/grow"
	"github.com/versatile-sh/vxc/parser/scan"
)

// NodeID is the index of a node in its File; 0 means no node.
type NodeID = uint32

// Kind is a node kind.
type Kind uint8

// NoTok is the token index of an absent token.
const NoTok = ^uint32(0)

// Group is a comment group: the indexes in File.Comments of its first comment and one past its last.
type Group struct{ Start, End uint32 }

// File is the node store of one file: node i is Kind[i], main token Tok[i], schema-defined words A[i] and B[i]; Parent(i) is computed on first use.
// Node 0 means none and node 1 is the Root; a File stays valid until its parser parses the next file.
type File struct {
	Src []byte

	TokKind []scan.Kind
	TokOff  []uint32
	TokEnd  []uint32
	Match   []uint32
	Lines   []uint32

	Kind  []Kind
	Tok   []uint32
	A     []uint32
	B     []uint32
	Extra []uint32

	NameOff  []uint32
	NameLen  []uint32
	NameHash []uint32

	Comments []uint32
	Groups   []Group

	Imports   []NodeID
	GoVersion string
	LineDirs  []scan.LineDirective
	Aborted   bool
	ScanEnd   uint32
	// Seen has bit k set once a node of Kind k was added; a node later set to KindNone keeps its bit, so Seen only over-approximates.
	Seen      [4]uint64
	nameTable []uint32
	parent    []NodeID
	parents   int
}

// Reset empties the store, keeping its buffers, and makes src the file it describes.
func (f *File) Reset(src []byte) {
	f.Src = src
	f.Kind = append(f.Kind[:0], KindNone)
	f.Tok = append(f.Tok[:0], NoTok)
	f.A = append(f.A[:0], 0)
	f.B = append(f.B[:0], 0)
	f.parents = 0
	f.Extra = append(f.Extra[:0], 0)
	f.NameOff, f.NameLen, f.NameHash = append(f.NameOff[:0], 0), append(f.NameLen[:0], 0), append(f.NameHash[:0], 0)
	f.Comments, f.Groups, f.Imports = f.Comments[:0], f.Groups[:0], f.Imports[:0]
	f.GoVersion = ""
	f.Aborted = false
	f.ScanEnd = 0
	f.Seen = [4]uint64{}
}

// Len returns the number of nodes, the placeholder included.
func (f *File) Len() int { return len(f.Kind) }

// Reserve makes room for n nodes and m list words, so a file of a known size is stored without regrowing.
func (f *File) Reserve(n, m int) {
	f.Kind, f.Tok, f.A, f.B = grow.To(f.Kind, n), grow.To(f.Tok, n), grow.To(f.A, n), grow.To(f.B, n)
	f.Extra = grow.To(f.Extra, m)
}

func (f *File) add(k Kind, tok, a, b uint32) NodeID {
	id := NodeID(len(f.Kind))
	if int(id) == cap(f.A) {
		f.Reserve(grow.Projected(int(id), int(tok), len(f.TokKind), 2*len(f.TokKind)+16), 0)
	}
	f.Kind = append(f.Kind, k)
	f.Seen[k>>6] |= 1 << (k & 63)
	f.Tok = append(f.Tok, tok)
	f.A = append(f.A, a)
	f.B = append(f.B, b)
	return id
}

// NewList appends ids to Extra as a list and returns its index; an empty list is index 0.
func (f *File) NewList(ids []NodeID) uint32 {
	if len(ids) == 0 {
		return 0
	}
	f.Extra = grow.Extra(f.Extra, len(ids)+1)
	at := uint32(len(f.Extra))
	f.Extra = append(f.Extra, uint32(len(ids)))
	f.Extra = append(f.Extra, ids...)
	return at
}

// List returns the node ids of the list at Extra index at, without copying.
func (f *File) List(at uint32) []NodeID {
	n := f.Extra[at]
	return f.Extra[at+1 : at+1+n]
}

// TokText returns the source text of token t without copying.
func (f *File) TokText(t uint32) []byte { return f.Src[f.TokOff[t]:f.TokEnd[t]] }

// Blank is the name id of "_", also given to the names the parser makes up after a syntax error.
const Blank uint32 = 0

var blank = []byte("_")

// Name returns the text of the name with id n without copying.
func (f *File) Name(n uint32) []byte {
	if n == Blank {
		return blank
	}
	return f.Src[f.NameOff[n] : f.NameOff[n]+f.NameLen[n]]
}

// Intern returns the name id of the identifier token t, adding the name on first use.
func (f *File) Intern(t uint32) uint32 {
	off, end := f.TokOff[t], f.TokEnd[t]
	text := f.Src[off:end]
	if len(text) == 1 && text[0] == '_' {
		return Blank
	}
	h := uint32(2166136261)
	for _, c := range text {
		h = (h ^ uint32(c)) * 16777619
	}
	if 2*len(f.NameOff) >= len(f.nameTable) {
		f.grow()
	}
	mask := uint32(len(f.nameTable) - 1)
	for i := h & mask; ; i = (i + 1) & mask {
		slot := f.nameTable[i]
		if slot == 0 {
			id := uint32(len(f.NameOff))
			f.NameOff = append(f.NameOff, off)
			f.NameLen = append(f.NameLen, end-off)
			f.NameHash = append(f.NameHash, h)
			f.nameTable[i] = id + 1
			return id
		}
		id := slot - 1
		if f.NameHash[id] == h && bytes.Equal(f.Name(id), text) {
			return id
		}
	}
}

// ResetNames empties the name table for a file of about tokens tokens.
func (f *File) ResetNames(tokens int) {
	size := 64
	for size < tokens/2 {
		size <<= 1
	}
	if cap(f.nameTable) >= size {
		f.nameTable = f.nameTable[:size]
		clear(f.nameTable)
		return
	}
	f.nameTable = make([]uint32, size)
}

func (f *File) grow() {
	old := len(f.nameTable)
	if old == 0 {
		old = 32
	}
	f.nameTable = make([]uint32, 2*old)
	mask := uint32(len(f.nameTable) - 1)
	for id, h := range f.NameHash {
		if id == int(Blank) {
			continue
		}
		i := h & mask
		for f.nameTable[i] != 0 {
			i = (i + 1) & mask
		}
		f.nameTable[i] = uint32(id) + 1
	}
}

// Parent returns the parent of node id, 0 for the root; the table is built on first use after the store changes size.
func (f *File) Parent(id NodeID) NodeID {
	if f.parents != len(f.Kind) {
		f.setParents()
	}
	return f.parent[id]
}

func (f *File) setParents() {
	n := len(f.Kind)
	f.parent = append(f.parent[:0], make([]NodeID, n)...)
	for id := NodeID(1); id < NodeID(n); id++ {
		f.Children(id, func(c NodeID) { f.parent[c] = id })
	}
	f.parents = n
}

// Each calls fn with every node of kind k, in construction order.
func (f *File) Each(k Kind, fn func(NodeID)) {
	for id, kind := range f.Kind {
		if kind == k {
			fn(NodeID(id))
		}
	}
}

// Walk visits id and its descendants depth first in source order, calling pre before and post after a node's children;
// when pre returns false the node's children and its post call are skipped. It keeps its own stack, no recursion.
func (f *File) Walk(id NodeID, pre func(NodeID) bool, post func(NodeID)) {
	var stack [32]walkFrame
	var kids [16]NodeID
	f.walk(id, pre, post, stack[:0], kids[:0])
}

// Walker is File.Walk with its stack kept from call to call, so a warm walk allocates nothing; one goroutine uses it.
type Walker struct {
	stack []walkFrame
	kids  []NodeID
}

type walkFrame struct {
	id   NodeID
	done bool
}

// Walk is File.Walk of f on the walker's buffers.
func (w *Walker) Walk(f *File, id NodeID, pre func(NodeID) bool, post func(NodeID)) {
	w.stack, w.kids = f.walk(id, pre, post, w.stack[:0], w.kids[:0])
}

func (f *File) walk(id NodeID, pre func(NodeID) bool, post func(NodeID), stack []walkFrame, kids []NodeID) ([]walkFrame, []NodeID) {
	stack = append(stack, walkFrame{id: id})
	add := func(c NodeID) { kids = append(kids, c) }
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if top.done {
			if post != nil {
				post(top.id)
			}
			continue
		}
		if pre != nil && !pre(top.id) {
			continue
		}
		stack = append(stack, walkFrame{id: top.id, done: true})
		kids = kids[:0]
		f.Children(top.id, add)
		for i := len(kids) - 1; i >= 0; i-- {
			stack = append(stack, walkFrame{id: kids[i]})
		}
	}
	return stack, kids
}

// LitText returns the text of token t as go/scanner reports it: comments and raw strings lose their carriage returns.
func (f *File) LitText(t uint32) string {
	b := f.TokText(t)
	if bytes.IndexByte(b, '\r') < 0 {
		return string(b)
	}
	switch {
	case f.TokKind[t] == scan.Comment:
		if b[1] == '/' && b[len(b)-1] == '\r' {
			b = b[:len(b)-1]
		}
		if bytes.IndexByte(b, '\r') >= 0 {
			b = stripCR(b, b[1] == '*')
		}
	case b[0] == '`':
		b = stripCR(b, false)
	}
	return string(b)
}

func stripCR(b []byte, comment bool) []byte {
	c := make([]byte, len(b))
	i := 0
	for j, ch := range b {
		if ch != '\r' || comment && i > len("/*") && c[i-1] == '*' && j+1 < len(b) && b[j+1] == '/' {
			c[i] = ch
			i++
		}
	}
	return c[:i]
}

// TokenFile adds a token.File for the store's source to fset, with the line table and line directives go/scanner had
// recorded (up to ScanEnd when the parse was aborted); relative directive names resolve against filename.
func (f *File) TokenFile(fset *token.FileSet, filename string) *token.File {
	file := fset.AddFile(filename, -1, len(f.Src))
	lines := make([]int, 0, len(f.Lines))
	for _, l := range f.Lines {
		if f.ScanEnd != 0 && l > f.ScanEnd {
			break
		}
		lines = append(lines, int(l))
	}
	file.SetLines(lines)
	dir, _ := filepath.Split(filename)
	for _, d := range f.LineDirs {
		if f.ScanEnd != 0 && uint32(d.Offset) >= f.ScanEnd {
			break
		}
		name := d.Filename
		if name == "" && d.HasColumn {
			name = file.Position(file.Pos(d.Offset)).Filename
		} else if name != "" {
			name = filepath.Clean(name)
			if !filepath.IsAbs(name) {
				name = filepath.Join(dir, name)
			}
		}
		file.AddLineColumnInfo(d.Next, name, d.Line, d.Column)
	}
	return file
}

// IdentOffset returns the offset of identifier node id, also for a name the parser made up after a syntax error.
func (f *File) IdentOffset(id NodeID) uint32 {
	n := f.Ident(id)
	if n.Tok() == NoTok {
		return n.Pos() - 1
	}
	return f.TokOff[n.Tok()]
}
