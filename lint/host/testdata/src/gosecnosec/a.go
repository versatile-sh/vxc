package gosecnosec

import "os"

func F() {
	_ = os.Mkdir("/tmp/x", 0o777) /* #nosec G301 */ // want `G301: Expect directory permissions to be 0750 or less`
}
