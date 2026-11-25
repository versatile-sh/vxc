package errorlintswitch

import (
	"bufio"
	"io"
)

func H(r *bufio.Reader) bool {
	_, err := r.ReadString('x')
	return err == io.ErrUnexpectedEOF
}

func S(r *bufio.Reader) int {
	_, err := r.ReadString('x')
	switch err {
	case io.ErrUnexpectedEOF:
		return 1
	case io.ErrClosedPipe: // want `switch on an error will fail on wrapped errors. Use errors.Is to check for specific errors`
		return 2
	}
	return 0
}

func T(r *bufio.Reader) int {
	_, err := r.ReadString('x')
	switch err {
	case io.ErrUnexpectedEOF:
		return 1
	}
	return 0
}
