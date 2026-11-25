//go:build linux && (cgo || !cgo) && (a || b || c || d || e || f || g || h || i || j || k)

package shapes

import "runtime"

func tags() {
	_ = runtime.GOOS == "windows"
	_ = runtime.GOOS == "linux"
}
