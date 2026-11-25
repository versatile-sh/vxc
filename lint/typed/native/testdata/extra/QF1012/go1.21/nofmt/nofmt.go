package nofmt

import "bytes"

func Sprintf(string, ...interface{}) string { return "" }

func none(buf *bytes.Buffer) {
	buf.WriteString(Sprintf("%d", 1))
	buf.Write([]byte(Sprintf("%d", 1)))
}
