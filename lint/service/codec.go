package service

import (
	"encoding/binary"
	"go/token"

	"github.com/versatile-sh/vxc/kit/port"
)

type outcome struct {
	excluded bool
	shallow  bool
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
	b := binary.AppendUvarint([]byte{flags}, uint64(o.bytes))
	b = binary.AppendUvarint(b, uint64(len(o.findings)))
	for _, f := range o.findings {
		for _, n := range []int{f.Pos.Offset, f.Pos.Line, f.Pos.Column, int(f.Severity)} {
			b = binary.AppendUvarint(b, uint64(n))
		}
		for _, s := range []string{f.Rule, f.Message, f.Package} {
			b = binary.AppendUvarint(b, uint64(len(s)))
			b = append(b, s...)
		}
	}
	return b
}

func decode(b []byte, path string) (outcome, bool) {
	if len(b) == 0 {
		return outcome{}, false
	}
	o := outcome{excluded: b[0]&1 != 0, shallow: b[0]&2 != 0}
	b = b[1:]
	bad := false
	num := func() int {
		v, n := binary.Uvarint(b)
		if n <= 0 || v > uint64(len(b))<<32 {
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
		s := string(b[:n])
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
		f.Pos = token.Position{Filename: path, Offset: num(), Line: num(), Column: num()}
		f.Severity = port.Severity(num())
		f.Rule, f.Message, f.Package = str(), str(), str()
	}
	return o, !bad && len(b) == 0
}
