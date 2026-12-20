package main

import (
	"crypto/rand"
	"crypto/rsa"
)

const secureKeyBits = 2048

func main() {
	_, _ = rsa.GenerateKey(rand.Reader, secureKeyBits)
}
