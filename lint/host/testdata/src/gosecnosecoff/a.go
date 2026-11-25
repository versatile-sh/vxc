package gosecnosecoff

import "os"

func F() {
	_ = os.Mkdir("/tmp/x", 0o777) // #nosec G301
}
