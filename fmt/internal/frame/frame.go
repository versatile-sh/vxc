// Package frame is the length-prefixed binary encoding of the formatter's on-disk caches: varints, strings and fixed
// byte arrays behind a magic header, with a sticky error so a truncated file reads as empty.
package frame

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
)

var errShort = errors.New("frame: truncated or malformed")

// Writer appends values to an in-memory frame that starts with a magic header.
type Writer struct{ buf []byte }

// NewWriter starts a frame with the given magic.
func NewWriter(magic string) *Writer { return &Writer{buf: []byte(magic)} }

// Uint appends an unsigned varint.
func (w *Writer) Uint(v uint64) { w.buf = binary.AppendUvarint(w.buf, v) }

// Int appends a signed varint.
func (w *Writer) Int(v int64) { w.buf = binary.AppendVarint(w.buf, v) }

// Bool appends one byte.
func (w *Writer) Bool(v bool) {
	if v {
		w.buf = append(w.buf, 1)
		return
	}
	w.buf = append(w.buf, 0)
}

// String appends a length-prefixed string.
func (w *Writer) String(s string) {
	w.Uint(uint64(len(s)))
	w.buf = append(w.buf, s...)
}

// Bytes appends b without a length prefix.
func (w *Writer) Bytes(b []byte) { w.buf = append(w.buf, b...) }

// Save writes the frame to path through a temporary file in the same directory, creating the directory.
func (w *Writer) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(w.buf); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Reader decodes a frame; after the first malformed value every read returns a zero value and Err reports it.
type Reader struct {
	buf []byte
	err error
}

// Load reads the frame at path and checks its magic.
func Load(path, magic string) (*Reader, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(b, []byte(magic)) {
		return nil, errShort
	}
	return &Reader{buf: b[len(magic):]}, nil
}

// Err is the first decoding error, nil when every read succeeded.
func (r *Reader) Err() error { return r.err }

func (r *Reader) fail() { r.err, r.buf = errShort, nil }

// Uint reads an unsigned varint.
func (r *Reader) Uint() uint64 {
	v, n := binary.Uvarint(r.buf)
	if n <= 0 {
		r.fail()
		return 0
	}
	r.buf = r.buf[n:]
	return v
}

// Int reads a signed varint.
func (r *Reader) Int() int64 {
	v, n := binary.Varint(r.buf)
	if n <= 0 {
		r.fail()
		return 0
	}
	r.buf = r.buf[n:]
	return v
}

// Count reads a length and rejects one larger than the bytes left, so a corrupt file cannot make a huge allocation.
func (r *Reader) Count() int {
	n := r.Uint()
	if n > uint64(len(r.buf)) {
		r.fail()
		return 0
	}
	return int(n)
}

// Bool reads one byte.
func (r *Reader) Bool() bool {
	if len(r.buf) < 1 {
		r.fail()
		return false
	}
	v := r.buf[0] != 0
	r.buf = r.buf[1:]
	return v
}

// String reads a length-prefixed string.
func (r *Reader) String() string {
	n := r.Count()
	s := string(r.buf[:n])
	r.buf = r.buf[n:]
	return s
}

// Fixed fills dst from the next len(dst) bytes.
func (r *Reader) Fixed(dst []byte) {
	if len(r.buf) < len(dst) {
		r.fail()
		return
	}
	copy(dst, r.buf)
	r.buf = r.buf[len(dst):]
}
