package shapes

import "runtime"

func odd() {
	_ = runtime.GOOS == "darwin"
}
