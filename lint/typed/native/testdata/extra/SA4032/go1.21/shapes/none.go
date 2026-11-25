package shapes

import "runtime"

func none() {
	_ = runtime.GOOS == "windows"
}
