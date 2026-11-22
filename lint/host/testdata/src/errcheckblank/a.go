package errcheckblank

import "os"

func F(v any) {
	_ = os.Remove("x") // want "Error return value of `os.Remove` is not checked"
	_ = v.(int)        // want "Error return value is not checked"
}
