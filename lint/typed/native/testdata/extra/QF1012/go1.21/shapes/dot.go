package shapes

import (
	"bytes"
	. "fmt"
)

type byte = uint8

func dotted(buf *bytes.Buffer) {
	buf.WriteString(Sprintf("%d", 1))
	buf.Write([]byte(Sprint(1)))
	buf.Write(([]byte)((Sprintln)(1)))
}
