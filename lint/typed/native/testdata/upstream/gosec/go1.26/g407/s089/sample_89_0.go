package main

import (
	"crypto/cipher"
)

func seal(aead cipher.AEAD, plaintext []byte) (ciphertext []byte, nonce []byte) {
	nonce = []byte("ILoveMyNonce")
	return aead.Seal(nil, nonce, plaintext, nil), nonce //@ diag("G407: Use of hardcoded IV/nonce for encryption by passing converted string by passing hardcoded constant")
}

func main() {}
