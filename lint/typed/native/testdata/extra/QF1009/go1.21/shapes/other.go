package shapes

import "example.com/lib"

func noImport() bool {
	return lib.Now() == *lib.Ptr()
}
