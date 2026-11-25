package shapes

import "runtime"

func test() {
	_ = runtime.GOOS == "darwin"
}
