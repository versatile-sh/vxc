package shapes

import "runtime"

func both() {
	_ = runtime.GOOS == "windows"
	_ = runtime.GOARCH == "arm64"
	_ = runtime.GOOS == "linux"
}
