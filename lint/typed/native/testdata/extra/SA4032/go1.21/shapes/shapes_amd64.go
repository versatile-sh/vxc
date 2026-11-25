package shapes

import "runtime"

func amd64() {
	_ = runtime.GOARCH == "amd64"
	_ = runtime.GOARCH == "arm64"
	_ = runtime.GOARCH != "386"
	_ = runtime.GOARCH == "riscv"
	_ = runtime.GOOS == "windows"
}
