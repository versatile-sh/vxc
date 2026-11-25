package gosecseverity

import (
	"crypto/md5"
	"math/rand"
	"os"
)

const password = "f62e5bcda4fae4f82370da0c6f20697b8f8447ef" // want `G101: Potential hardcoded credentials`

func F(name string) [16]byte {
	_ = rand.Int() // want `G404: Use of weak random number generator`
	_ = os.Mkdir("/tmp/x", 0o777)
	return md5.Sum([]byte(name + password))
}
