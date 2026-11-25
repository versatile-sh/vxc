package errorlintallowed

import (
	"bufio"
	"io"
)

func H(r *bufio.Reader) bool {
	_, err := r.ReadString('x')
	return err == io.ErrUnexpectedEOF
}

func K(w *bufio.Writer) bool {
	_, err := w.WriteString("x")
	return err == io.ErrShortWrite
}

func L(w *bufio.Writer) bool {
	_, err := w.WriteRune('x')
	return err == io.ErrUnexpectedEOF // want `comparing with == will fail on wrapped errors`
}
