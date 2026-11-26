// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file is the string replacer, the ASCII helpers and the case styles of github.com/golangci/misspell v0.8.0
// (MIT; the replacer is a modified strings.Replacer of the Go standard library, BSD 3-Clause), see NOTICE. They run
// only on the lines the scan in scan.go flags, so the matching rules, the priorities and the case handling are the
// upstream ones.

package misspell

import (
	"io"
	"strings"
)

type stringReplacer struct {
	r replacer
}

type replacer interface {
	Replace(s string) string
	WriteString(w io.Writer, s string) (n int, err error)
}

func newStringReplacer(oldnew ...string) *stringReplacer {
	if len(oldnew)%2 == 1 {
		panic("strings.NewReplacer: odd argument count")
	}

	return &stringReplacer{r: makeGenericReplacer(oldnew)}
}

func (r *stringReplacer) Replace(s string) string {
	return r.r.Replace(s)
}

func (r *stringReplacer) WriteString(w io.Writer, s string) (int, error) {
	return r.r.WriteString(w, s)
}

type trieNode struct {
	value string

	priority int

	prefix string
	next   *trieNode

	table []*trieNode
}

func (t *trieNode) add(key, val string, priority int, r *genericReplacer) {
	if key == "" {
		if t.priority == 0 {
			t.value = val
			t.priority = priority
		}

		return
	}

	if t.prefix != "" {

		var n int
		for ; n < len(t.prefix) && n < len(key); n++ {
			if t.prefix[n] != key[n] {
				break
			}
		}

		switch n {
		case len(t.prefix):
			t.next.add(key[n:], val, priority, r)
		case 0:

			var prefixNode *trieNode
			if len(t.prefix) == 1 {
				prefixNode = t.next
			} else {
				prefixNode = &trieNode{
					prefix: t.prefix[1:],
					next:   t.next,
				}
			}

			keyNode := new(trieNode)
			t.table = make([]*trieNode, r.tableSize)
			t.table[r.mapping[t.prefix[0]]] = prefixNode
			t.table[r.mapping[key[0]]] = keyNode
			t.prefix = ""
			t.next = nil

			keyNode.add(key[1:], val, priority, r)
		default:

			next := &trieNode{
				prefix: t.prefix[n:],
				next:   t.next,
			}
			t.prefix = t.prefix[:n]
			t.next = next
			next.add(key[n:], val, priority, r)
		}

		return
	}

	if t.table != nil {

		m := r.mapping[key[0]]
		if t.table[m] == nil {
			t.table[m] = new(trieNode)
		}

		t.table[m].add(key[1:], val, priority, r)

		return
	}

	t.prefix = key
	t.next = new(trieNode)
	t.next.add("", val, priority, r)
}

type genericReplacer struct {
	root trieNode

	tableSize int

	mapping [256]byte
}

func makeGenericReplacer(oldnew []string) *genericReplacer {
	r := new(genericReplacer)

	for i := 0; i < len(oldnew); i += 2 {
		key := strings.ToLower(oldnew[i])
		for j := range len(key) {
			r.mapping[key[j]] = 1
		}
	}

	for _, b := range r.mapping {
		r.tableSize += int(b)
	}

	var index byte

	for i, b := range r.mapping {
		if b == 0 {
			r.mapping[i] = byte(r.tableSize & 0xff)
		} else {
			r.mapping[i] = index
			index++
		}
	}

	r.root.table = make([]*trieNode, r.tableSize)

	for i := 0; i < len(oldnew); i += 2 {
		r.root.add(strings.ToLower(oldnew[i]), oldnew[i+1], len(oldnew)-i, r)
	}

	return r
}

func (r *genericReplacer) Replace(s string) string {
	buf := make(appendSliceWriter, 0, len(s))
	_, _ = r.WriteString(&buf, s)

	return string(buf)
}

func (r *genericReplacer) WriteString(w io.Writer, s string) (n int, err error) {
	sw := getStringWriter(w)

	var (
		last, wn       int
		prevMatchEmpty bool
	)

	for i := 0; i <= len(s); {

		if i != len(s) && r.root.priority == 0 {
			index := int(r.mapping[byteToLower(s[i])])
			if index == r.tableSize || r.root.table[index] == nil {
				i++
				continue
			}
		}

		val, keylen, match := r.lookup(s[i:], prevMatchEmpty)

		prevMatchEmpty = match && keylen == 0
		if match {
			orig := s[i : i+keylen]
			switch caseStyle(orig) {
			case caseUnknown:

			case caseUpper:
				val = strings.ToUpper(val)
			case caseLower:
				val = strings.ToLower(val)
			case caseTitle:
				if len(val) < 2 {
					val = strings.ToUpper(val)
				} else {
					val = strings.ToUpper(val[:1]) + strings.ToLower(val[1:])
				}
			}

			wn, err = sw.WriteString(s[last:i])
			n += wn

			if err != nil {
				return n, err
			}

			wn, err = sw.WriteString(val)
			n += wn

			if err != nil {
				return n, err
			}

			i += keylen
			last = i

			continue
		}

		i++
	}

	if last != len(s) {
		wn, err = sw.WriteString(s[last:])
		n += wn
	}

	return n, err
}

func (r *genericReplacer) lookup(s string, ignoreRoot bool) (val string, keylen int, found bool) {

	bestPriority := 0
	node := &r.root
	n := 0

	for node != nil {
		if node.priority > bestPriority && (!ignoreRoot || node != &r.root) {
			bestPriority = node.priority
			val = node.value
			keylen = n
			found = true
		}

		if s == "" {
			break
		}

		if node.table != nil {
			index := r.mapping[byteToLower(s[0])]
			if int(index) == r.tableSize {
				break
			}

			node = node.table[index]
			s = s[1:]
			n++
		} else if node.prefix != "" && stringHasPrefixFold(s, node.prefix) {
			n += len(node.prefix)
			s = s[len(node.prefix):]
			node = node.next
		} else {
			break
		}
	}

	return val, keylen, found
}

type appendSliceWriter []byte

func (w *appendSliceWriter) Write(p []byte) (int, error) {
	*w = append(*w, p...)
	return len(p), nil
}

func (w *appendSliceWriter) WriteString(s string) (int, error) {
	*w = append(*w, s...)
	return len(s), nil
}

type stringWriter struct {
	w io.Writer
}

func (w stringWriter) WriteString(s string) (int, error) {
	return w.w.Write([]byte(s))
}

func getStringWriter(w io.Writer) io.StringWriter {
	sw, ok := w.(io.StringWriter)
	if !ok {
		sw = stringWriter{w}
	}

	return sw
}

func byteToLower(eax byte) byte {
	ebx := eax&byte(0x7f) + byte(0x25)
	ebx = ebx&byte(0x7f) + byte(0x1a)
	ebx = ((ebx & ^eax) >> 2) & byte(0x20)

	return eax + ebx
}

func stringEqualFold(s1, s2 string) bool {
	if len(s1) != len(s2) {
		return false
	}

	for i := range len(s1) {
		c1 := s1[i]
		c2 := s2[i]

		if c1 != c2 {
			c1 |= 'a' - 'A'

			c2 |= 'a' - 'A'
			if c1 != c2 || c1 < 'a' || c1 > 'z' {
				return false
			}
		}
	}

	return true
}

func stringHasPrefixFold(s1, s2 string) bool {

	if len(s1) < len(s2) {
		return false
	}

	if len(s1) == len(s2) {
		return stringEqualFold(s1, s2)
	}

	return stringEqualFold(s1[:len(s2)], s2)
}

type wordCase int

const (
	caseUnknown wordCase = iota
	caseLower
	caseUpper
	caseTitle
)

func caseStyle(word string) wordCase {
	upperCount := 0
	lowerCount := 0

	for i := range len(word) {
		ch := word[i]
		switch {
		case ch >= 'a' && ch <= 'z':
			lowerCount++
		case ch >= 'A' && ch <= 'Z':
			upperCount++
		}
	}

	switch {
	case upperCount != 0 && lowerCount == 0:
		return caseUpper
	case upperCount == 0 && lowerCount != 0:
		return caseLower
	case upperCount == 1 && lowerCount > 0 && word[0] >= 'A' && word[0] <= 'Z':
		return caseTitle
	}

	return caseUnknown
}
