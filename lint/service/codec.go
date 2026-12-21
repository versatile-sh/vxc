package service

import (
	"encoding/binary"
	"go/token"
	"math"

	"github.com/versatile-sh/vxc/kit/port"
)

type outcome struct {
	excluded bool
	shallow  bool
	plain    bool
	bytes    int
	findings []port.Finding
}

func encode(o outcome) []byte {
	var flags byte
	if o.excluded {
		flags |= 1
	}
	if o.shallow {
		flags |= 2
	}
	if o.plain {
		flags |= 4
	}
	b := binary.AppendVarint([]byte{flags}, int64(o.bytes))
	b = binary.AppendVarint(b, int64(len(o.findings)))
	for _, f := range o.findings {
		b = binary.AppendVarint(b, int64(len(f.Pos.Filename)))
		b = append(b, f.Pos.Filename...)
		for _, n := range []int{f.Pos.Offset, f.Pos.Line, f.Pos.Column} {
			b = binary.AppendVarint(b, int64(n))
		}
		b = append(b, byte(f.Severity))
		for _, s := range []string{f.Rule, f.Message, f.Package} {
			b = binary.AppendVarint(b, int64(len(s)))
			b = append(b, s...)
		}
	}
	return b
}

func decode(b []byte) (outcome, bool) {
	if len(b) == 0 {
		return outcome{}, false
	}
	o := outcome{excluded: b[0]&1 != 0, shallow: b[0]&2 != 0, plain: b[0]&4 != 0}
	text := string(b)
	b = b[1:]
	bad := false
	num := func() int {
		v, n := binary.Varint(b)
		if n <= 0 || v < 0 || v > math.MaxInt32 {
			bad = true
			return 0
		}
		b = b[n:]
		return int(v)
	}
	str := func() string {
		n := num()
		if bad || n > len(b) {
			bad = true
			return ""
		}
		at := len(text) - len(b)
		s := text[at : at+n]
		b = b[n:]
		return s
	}
	o.bytes = num()
	count := num()
	if bad || count > len(b) {
		return outcome{}, false
	}
	if count > 0 {
		o.findings = make([]port.Finding, count)
	}
	for i := range o.findings {
		f := &o.findings[i]
		name := str()
		f.Pos = token.Position{Filename: name, Offset: num(), Line: num(), Column: num()}
		if len(b) == 0 {
			return outcome{}, false
		}
		f.Severity, b = port.Severity(b[0]), b[1:]
		f.Rule, f.Message, f.Package = str(), str(), str()
	}
	return o, !bad && len(b) == 0
}
