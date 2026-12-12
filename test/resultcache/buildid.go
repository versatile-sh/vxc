package resultcache

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"math"
	"os"
)

const (
	headBytes   = 1 << 16
	lcUUID      = 0x1b
	machoHeader = 32
)

var goIDMarker = []byte("\xff Go build ID: \"")

func buildIDRanges(f *os.File) [][2]int64 {
	if ef, err := elf.NewFile(f); err == nil {
		var out [][2]int64
		for _, name := range []string{".note.go.buildid", ".note.gnu.build-id"} {
			if s := ef.Section(name); s != nil && s.Type != elf.SHT_NOBITS && s.Offset <= math.MaxInt64 && s.Size <= math.MaxInt64 {
				out = append(out, [2]int64{int64(s.Offset), int64(s.Size)})
			}
		}
		return out
	}
	head := make([]byte, headBytes)
	n, _ := f.ReadAt(head, 0)
	head = head[:n]
	out := goIDRange(head)
	return append(out, machoUUIDRange(head)...)
}

func goIDRange(head []byte) [][2]int64 {
	i := bytes.Index(head, goIDMarker)
	if i < 0 {
		return nil
	}
	from := i + len(goIDMarker)
	end := bytes.IndexByte(head[from:], '"')
	if end < 0 {
		return nil
	}
	return [][2]int64{{int64(from), int64(end)}}
}

func machoUUIDRange(head []byte) [][2]int64 {
	if len(head) < machoHeader || binary.LittleEndian.Uint32(head) != 0xfeedfacf {
		return nil
	}
	count := int(binary.LittleEndian.Uint32(head[16:]))
	at := machoHeader
	for range count {
		if at+8 > len(head) {
			return nil
		}
		cmd, size := binary.LittleEndian.Uint32(head[at:]), int(binary.LittleEndian.Uint32(head[at+4:]))
		if cmd == lcUUID && at+24 <= len(head) {
			return [][2]int64{{int64(at + 8), 16}}
		}
		if size < 8 {
			return nil
		}
		at += size
	}
	return nil
}
