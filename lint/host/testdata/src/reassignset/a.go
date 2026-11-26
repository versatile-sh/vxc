package reassignset

import (
	"io"
	"net/http"
)

func A() {
	io.EOF = nil
	http.ErrAbortHandler = nil
	http.DefaultClient = &http.Client{} // want "reassigning variable DefaultClient in other package http"
	http.DefaultServeMux = nil
}
