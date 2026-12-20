package main

import (
	"crypto/cipher"
	"io"
)

func stream(r io.Reader, block cipher.Block) cipher.Stream {
	var iv [16]byte
	r.Read(iv[:]) //@ diag("G104: Errors unhandled")
	return cipher.NewCTR(block, iv[:])
}

func main() {}
