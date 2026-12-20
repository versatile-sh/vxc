package main

import (
	"crypto/rand"
	"crypto/rsa"
)

func main() {
	_, _ = rsa.GenerateKey(rand.Reader, 1<<10) //@ diag("G403: RSA keys should be at least 2048 bits")
}
