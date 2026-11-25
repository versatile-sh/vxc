package adrref

import "bytes"

// Position is a 1-based line and column in a .proto file.
type Position struct{ Line, Col int }

// Message is the text the rule reports, in Go files and .proto files alike.
const Message = message

// ProtoComments returns the start of each line or block comment in proto source that holds a design-record reference;
// string literals are not read.
func ProtoComments(src []byte) []Position {
	var out []Position
	line, col := 1, 1
	for i := 0; i < len(src); {
		start := Position{Line: line, Col: col}
		end := i + 1
		switch {
		case src[i] == '"' || src[i] == '\'':
			end = stringEnd(src, i)
		case bytes.HasPrefix(src[i:], []byte("//")):
			end = len(src)
			if n := bytes.IndexByte(src[i:], '\n'); n >= 0 {
				end = i + n
			}
		case bytes.HasPrefix(src[i:], []byte("/*")):
			end = len(src)
			if n := bytes.Index(src[i+2:], []byte("*/")); n >= 0 {
				end = i + 2 + n + 2
			}
		}
		if src[i] == '/' && end > i+1 && matches(src[i:end]) {
			out = append(out, start)
		}
		for _, b := range src[i:end] {
			if b == '\n' {
				line, col = line+1, 1
			} else {
				col++
			}
		}
		i = end
	}
	return out
}

func stringEnd(src []byte, i int) int {
	quote := src[i]
	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case quote, '\n':
			return j + 1
		}
	}
	return len(src)
}
