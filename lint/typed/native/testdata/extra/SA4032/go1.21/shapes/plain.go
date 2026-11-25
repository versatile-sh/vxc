// Comment before.

//go:build linux

package shapes

import "runtime"

func plain() {
	_ = runtime.GOOS == "windows"
}
