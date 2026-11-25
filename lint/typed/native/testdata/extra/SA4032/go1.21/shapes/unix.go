//go:build unix && !darwin

package shapes

import "runtime"

func unix() {
	_ = runtime.GOOS == "windows"
	_ = runtime.GOOS == "darwin"
	_ = runtime.GOOS == "ios"
	_ = runtime.GOOS == "plan9"
	_ = runtime.GOARCH == "wasm"
}
