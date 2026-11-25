package gosec

import (
	"crypto/md5" // want `G501: Blocklisted import crypto/md5: weak cryptographic primitive`
	"fmt"
	"math/rand"
	"os"
)

const password = "f62e5bcda4fae4f82370da0c6f20697b8f8447ef" // want `G101: Potential hardcoded credentials`

func F(name string) {
	_ = md5.Sum([]byte(name))              // want `G401: Use of weak cryptographic primitive`
	_ = rand.Int()                         // want `G404: Use of weak random number generator \(math/rand or math/rand/v2 instead of crypto/rand\)`
	_ = os.Mkdir("/tmp/x", 0o777)          // want `G301: Expect directory permissions to be 0750 or less`
	_ = os.WriteFile("/tmp/y", nil, 0o644) // want `G303: File creation in shared tmp directory without using ioutil.Tempfile` `G306: Expect WriteFile permissions to be 0600 or less`
	fmt.Println(password)
	_, _ = os.Open(name) // want `G304: Potential file inclusion via variable`
	var x int64 = 300
	_ = int8(x)                   // want `G115: integer overflow conversion int64 -> int8`
	_ = os.Mkdir("/tmp/z", 0o777) // #nosec G301
}
