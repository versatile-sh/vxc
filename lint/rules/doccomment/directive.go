package doccomment

import "bytes"

var directivePrefixes = [][]byte{[]byte("//go:"), []byte("//line "), []byte("//export "), []byte("//extern "), []byte("// +build "), []byte("//+build ")}

func isDirective(text []byte) bool {
	for _, p := range directivePrefixes {
		if bytes.HasPrefix(text, p) {
			return true
		}
	}
	if !bytes.HasPrefix(text, []byte("//")) {
		return false
	}
	i := 2
	for i < len(text) && (text[i] >= 'a' && text[i] <= 'z' || text[i] >= '0' && text[i] <= '9') {
		i++
	}
	if i == 2 || i+1 >= len(text) || text[i] != ':' {
		return false
	}
	switch text[i+1] {
	case ' ', '\t', '\n', '\f', '\r':
		return false
	}
	return true
}
