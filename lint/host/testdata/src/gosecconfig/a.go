package gosecconfig

import (
	"fmt"
	"os"
)

const password = "f62e5bcda4fae4f82370da0c6f20697b8f8447ef"

const example = "f62e5bcda4fae4f82370da0c6f20697b8f8447ef" // want `G101: Potential hardcoded credentials`

func F() {
	_ = os.Mkdir("/tmp/x", 0o777)
	_ = os.WriteFile("/tmp/y", nil, 0o644) // want `G303: File creation in shared tmp directory without using ioutil.Tempfile`
	_ = os.WriteFile("/tmp/y", nil, 0o666) // want `G303: File creation in shared tmp directory without using ioutil.Tempfile` `G306: Expect WriteFile permissions to be 0644 or less`
	_ = os.Chmod("/tmp/z", 0o777)          // #nosec G302
	_ = os.Chmod("/tmp/z", 0o777)          // #mine G302
	fmt.Println(password, example)
}
