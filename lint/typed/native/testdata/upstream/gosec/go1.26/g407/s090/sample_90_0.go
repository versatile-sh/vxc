package main

import (
	"crypto/cipher"
)

func seal(aead cipher.AEAD, plaintext []byte) (ciphertext []byte, nonce []byte) {
	nonce = make([]byte, aead.NonceSize())
	return aead.Seal(nil, nonce, plaintext, nil), nonce //@ diag("G407: Use of hardcoded IV/nonce for encryption by passing a zeroed buffer from make")
}

func main() {}
