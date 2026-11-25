package gosecexclude

import (
	"crypto/md5" // want `G501: Blocklisted import crypto/md5`
	"math/rand"
)

const password = "f62e5bcda4fae4f82370da0c6f20697b8f8447ef"

func F(name string) [16]byte {
	_ = rand.Int()
	return md5.Sum([]byte(name + password)) // want `G401: Use of weak cryptographic primitive`
}
