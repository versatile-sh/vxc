package shapes

import "io"

type B byte

func old(w io.Writer, b []byte, defined []B) {
	io.WriteString(w, string(b))
	io.WriteString(w, string(defined))
}
