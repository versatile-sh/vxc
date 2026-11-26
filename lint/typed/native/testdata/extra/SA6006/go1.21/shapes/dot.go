package shapes

import . "io"

func dotted(w Writer, b []byte) {
	WriteString(w, string(b))
}
