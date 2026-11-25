package m

import (
	"encoding/json"
	"fmt"
	"os"
	"unsafe"
)

type T struct{}

func (T) ReadByte() int { return 0 }

func Exported() {}

func F(f *os.File, u uintptr) {
	os.Remove("x")
	f.Close()
	fmt.Fprintln(os.Stdout, "x")
	json.Unmarshal(nil, nil)
	_ = unsafe.Pointer(u)
	for {
		switch {
		case true:
			break
		}
	}
}
