package reassignempty

import "io"

func A() {
	io.EOF = nil // want "reassigning variable EOF in other package io"
}
