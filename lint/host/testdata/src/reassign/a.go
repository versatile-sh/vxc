package reassign

import (
	"io"
	"net/http"
)

func A() {
	io.EOF = nil               // want "reassigning variable EOF in other package io"
	http.ErrAbortHandler = nil // want "reassigning variable ErrAbortHandler in other package http"
	http.DefaultClient = &http.Client{}
}
