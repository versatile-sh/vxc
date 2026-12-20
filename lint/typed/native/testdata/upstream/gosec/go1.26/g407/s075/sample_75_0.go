package main

import (
	"crypto/cipher"
	"crypto/rand"
)

func seal(aead cipher.AEAD, plaintext []byte) []byte {
	nonce := make([]byte, 12)
	rand.Read(nonce[:6])
	return aead.Seal(nil, nonce, plaintext, nil) //@ diag("G407: Use of hardcoded IV/nonce for encryption by passing a zeroed buffer from make")
}

func main() {}
