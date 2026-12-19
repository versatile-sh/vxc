package main

import (
	"crypto/rand"
	"crypto/rsa"
)

const weakKeyBits = 1024

func main() {
	_, _ = rsa.GenerateKey(rand.Reader, weakKeyBits) //@ diag("G403: RSA keys should be at least 2048 bits")
}
