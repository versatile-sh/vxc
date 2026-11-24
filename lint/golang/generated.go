package golang

import "bytes"

var generatedPrefix, generatedSuffix = []byte("// Code generated "), []byte(" DO NOT EDIT.")

// GeneratedHeader reports whether a line comment before the first token of src is the generated marker of go/ast's
// IsGenerated, reading no further than that token. It may answer false for a file IsGenerated accepts, never true for one it rejects.
func GeneratedHeader(src []byte) bool {
	src = bytes.TrimPrefix(src, []byte("\xef\xbb\xbf"))
	for {
		src = bytes.TrimLeft(src, " \t\r\n")
		switch {
		case bytes.HasPrefix(src, []byte("//")):
			line, rest, _ := bytes.Cut(src, []byte("\n"))
			if tail, ok := bytes.CutPrefix(bytes.TrimSuffix(line, []byte("\r")), generatedPrefix); ok && bytes.HasSuffix(tail, generatedSuffix) {
				return true
			}
			src = rest
		case bytes.HasPrefix(src, []byte("/*")):
			_, rest, ok := bytes.Cut(src[2:], []byte("*/"))
			if !ok {
				return false
			}
			src = rest
		default:
			return false
		}
	}
}
