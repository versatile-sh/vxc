package shapes

import (
	"io"
	stdio "io"
	"os"

	fake "example.com/io"
)

type Bytes []byte

type B byte

type writer struct{}

func (writer) WriteString(w io.Writer, s string) (int, error) { return 0, nil }

func (writer) Write(b []byte) (int, error) { return 0, nil }

func shapes(w io.Writer, b []byte, bs Bytes, defined []B, s string, r []rune, arr [4]byte) {
	io.WriteString(w, string(b))
	io.WriteString(w, (string)(b))
	io.WriteString(w, string((b)))
	io.WriteString(w, (string(b)))
	(io.WriteString)(w, string(b))
	stdio.WriteString(w, string(b))
	io.WriteString(os.Stdout, string(bs))
	io.WriteString(w, string(defined))
	io.WriteString(w, string(s))
	io.WriteString(w, string(r))
	io.WriteString(w, string(arr[:]))
	io.WriteString(w, s)
	fake.WriteString(w, string(b))
	writer{}.WriteString(w, string(b))
	f := io.WriteString
	f(w, string(b))
	_, _ = io.WriteString(w, string(b))
	defer io.WriteString(w, string(b))
	go io.WriteString(w, string(b))
	io.WriteString(w, string(b[1:]))
	io.WriteString(w, string(append(b, 'x')))
}

func shadow(w io.Writer, b []byte) {
	string := func(b []byte) string { return "" }
	io.WriteString(w, string(b))
}
