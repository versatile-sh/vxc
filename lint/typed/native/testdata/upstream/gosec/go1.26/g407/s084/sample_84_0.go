package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
)

func main() {
	var iv [16]byte
	io.ReadFull(rand.Reader, iv[:]) //@ diag("G104: Errors unhandled")
	block, _ := aes.NewCipher([]byte("12345678123456781234567812345678"))
	_ = cipher.NewCTR(block, iv[:])
}
