package cache

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"math"
)

var magic = []byte("vxfmt-cache-4\n")

var crcTable = crc32.MakeTable(crc32.Castagnoli)

func encode(m map[string]entry) []byte {
	b := binary.AppendUvarint(bytes.Clone(magic), uint64(len(m)))
	for path, e := range m {
		b = binary.AppendUvarint(b, uint64(len(path)))
		b = append(b, path...)
		b = binary.AppendVarint(b, e.Size)
		b = binary.AppendVarint(b, e.MTime)
		b = binary.AppendVarint(b, e.CTime)
		b = append(b, e.Key[:]...)
		b = append(b, e.Dir[:]...)
		var flags byte
		if e.Unformatted {
			flags = 1
		}
		flags |= byte(e.Scope) << 1
		b = append(b, flags)
		b = binary.AppendVarint(b, e.Stamped)
	}
	return binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, crcTable))
}

func decode(data []byte) map[string]entry {
	if len(data) < len(magic)+4 || !bytes.HasPrefix(data, magic) {
		return nil
	}
	body := data[:len(data)-4]
	if binary.LittleEndian.Uint32(data[len(body):]) != crc32.Checksum(body, crcTable) {
		return nil
	}
	text := string(body)
	d := decoder{b: body[len(magic):], text: text[len(magic):]}
	n := d.uvarint()
	m := make(map[string]entry, min(n, uint64(len(d.b))))
	for range n {
		path := d.str()
		var e entry
		e.Size, e.MTime, e.CTime = d.varint(), d.varint(), d.varint()
		copy(e.Key[:], d.take(len(e.Key)))
		copy(e.Dir[:], d.take(len(e.Dir)))
		flags := d.take(1)[0]
		e.Unformatted, e.Scope = flags&1 != 0, Scope(flags>>1&3)
		e.Stamped = d.varint()
		if d.bad {
			return nil
		}
		m[path] = e
	}
	if d.bad || len(d.b) != 0 {
		return nil
	}
	return m
}

type decoder struct {
	b    []byte
	text string
	bad  bool
}

func (d *decoder) uvarint() uint64 {
	v, n := binary.Uvarint(d.b)
	if n <= 0 {
		d.bad = true
		return 0
	}
	d.skip(n)
	return v
}

func (d *decoder) varint() int64 {
	v, n := binary.Varint(d.b)
	if n <= 0 {
		d.bad = true
		return 0
	}
	d.skip(n)
	return v
}

func (d *decoder) skip(n int) {
	d.b = d.b[n:]
	d.text = d.text[n:]
}

func (d *decoder) take(n int) []byte {
	if d.bad || n > len(d.b) {
		d.bad = true
		return make([]byte, max(n, 1))
	}
	out := d.b[:n]
	d.skip(n)
	return out
}

func (d *decoder) str() string {
	n := d.uvarint()
	if d.bad || n > uint64(len(d.b)) || n > math.MaxInt32 {
		d.bad = true
		return ""
	}
	s := d.text[:n]
	d.skip(int(n))
	return s
}
