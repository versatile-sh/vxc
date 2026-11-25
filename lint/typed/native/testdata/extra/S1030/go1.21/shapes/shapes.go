package shapes

import (
	"bytes"
	stdbytes "bytes"
	"strings"

	other "example.com/bytes"
)

type text = string

type name string

type octets = []byte

type raw []byte

type octet = byte

type embeds struct{ bytes.Buffer }

type holds struct {
	buf  bytes.Buffer
	ptr  *bytes.Buffer
	bufs []bytes.Buffer
}

func (h *holds) get() *bytes.Buffer { return h.ptr }

func conversions(buf bytes.Buffer, ptr *bytes.Buffer, e embeds, h holds, sb strings.Builder, o other.Buffer, m map[string]int) {
	_ = string(buf.Bytes())
	_ = []byte(buf.String())
	_ = string(ptr.Bytes())
	_ = []byte(ptr.String())
	_ = string((buf.Bytes()))
	_ = string((buf).Bytes())
	_ = string((buf.Bytes)())
	_ = (string)(buf.Bytes())
	_ = []byte((ptr).String())
	_ = ([]byte)(ptr.String())
	_ = text(buf.Bytes())
	_ = name(buf.Bytes())
	_ = octets(buf.String())
	_ = raw(buf.String())
	_ = []octet(buf.String())
	_ = []uint8(buf.String())
	_ = []rune(buf.String())
	_ = string(e.Bytes())
	_ = []byte(e.String())
	_ = string(e.Buffer.Bytes())
	_ = string(h.buf.Bytes())
	_ = string(h.ptr.Bytes())
	_ = string(h.bufs[0].Bytes())
	_ = string(h.get().Bytes())
	_ = []byte(h.get().String())
	_ = string(bytes.NewBufferString("x").Bytes())
	_ = string(new(stdbytes.Buffer).Bytes())
	_ = string((&bytes.Buffer{}).Bytes())
	_ = []byte(sb.String())
	_ = string(o.Bytes())
	_ = []byte(o.String())
	_ = string(buf.String())
	_ = []byte(buf.Bytes())
	_ = string(buf.Bytes()[1:])
	_ = string(buf.Next(1))
	_ = m[string(buf.Bytes())]
	_ = m[(string(buf.Bytes()))]
	_ = string(buf.Bytes())[0]
	_ = []byte(buf.String())[0]
	_ = map[string]int{string(buf.Bytes()): 1}
	_ = len(string(buf.Bytes()))
	_ = string(ptr.
		Bytes())
	bs := buf.Bytes
	_ = string(bs())
	_ = string((*bytes.Buffer).Bytes(ptr))
}

func generic[S ~string, B ~[]byte](buf *bytes.Buffer) (S, B) {
	return S(buf.Bytes()), B(buf.String())
}
