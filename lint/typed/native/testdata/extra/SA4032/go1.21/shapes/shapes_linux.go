package shapes

import (
	"runtime"
	rt "runtime"
)

const GOOS = "linux"

func linux() {
	_ = runtime.GOOS == "linux"
	_ = runtime.GOOS == "windows"
	_ = runtime.GOOS != "darwin"
	_ = runtime.GOOS == "android"
	_ = runtime.GOOS == "nonsense"
	_ = (runtime.GOOS == "windows")
	_ = ((runtime.GOOS) == ("windows"))
	_ = rt.GOOS == "windows"
	_ = "windows" == runtime.GOOS
	_ = runtime.GOARCH == "amd64"
	_ = GOOS == "windows"
	_ = runtime.GOOS == `windows`
	switch runtime.GOOS {
	case "windows":
	}
}
