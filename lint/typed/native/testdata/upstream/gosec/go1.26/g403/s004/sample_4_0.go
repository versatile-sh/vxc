package main

import (
	"crypto/rand"
	"crypto/rsa"
)

func generate(bits int) {
	_, _ = rsa.GenerateKey(rand.Reader, bits)
}
