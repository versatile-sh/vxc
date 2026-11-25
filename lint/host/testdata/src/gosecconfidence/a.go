package gosecconfidence

import (
	"math/rand"
	"os"
)

const password = "f62e5bcda4fae4f82370da0c6f20697b8f8447ef"

func F(name string) string {
	_ = rand.Int()
	_ = os.Mkdir("/tmp/x", 0o777) // want `G301: Expect directory permissions to be 0750 or less`
	_, _ = os.Open(name)          // want `G304: Potential file inclusion via variable`
	return password
}
