package shapes

import (
	"bytes"
	"encoding/binary"
	"io"
	"net/url"
	. "regexp"
	sc "strconv"
	"strings"
	"time"

	other "example.com/strconv"
)

const (
	zero    = 0
	badBase = 1
	layout  = "2006-01-02 15:04:05 MST"
)

type myInt int

type point struct {
	X, Y int32
}

type mixed struct {
	X int32
	Y int
}

func three() (io.Writer, binary.ByteOrder, int) { return nil, nil, 0 }

func shapes(w io.Writer, re *Regexp, b []byte) {
	sc.ParseInt("1", badBase, 64)
	sc.ParseInt("1", 0, 65)
	sc.FormatInt(1, (badBase))
	sc.FormatFloat(1, 'z', -1, 64)
	sc.FormatFloat(1, myFmt, -1, 16)
	sc.AppendInt(nil, 1, 40)
	sc.ParseComplex("1", 32)
	sc.FormatComplex(1, 'q', -1, 128)
	other.ParseInt("1", 1, 99)
	other.FormatInt(1, 1)
	MustCompile("(")
	Compile(`\8`)
	re.FindAllString("", zero)
	re.FindAllStringSubmatchIndex("", -1)
	strings.TrimRight("x", "xx")
	strings.Trim("x", "é")
	strings.IndexAny("x", "\x80")
	strings.ContainsAny("x", "ok")
	time.Parse(layout, "")
	time.Parse("2006-01-02_Z07:00", "")
	time.Parse("Mon Jan 02 2006 25:04", "")
	url.Parse(":foo")
	url.Parse("http://[::1")
	binary.Write(w, binary.LittleEndian, 1)
	binary.Write(w, binary.LittleEndian, int32(1))
	binary.Write(w, binary.LittleEndian, myInt(1))
	binary.Write(w, binary.LittleEndian, point{})
	binary.Write(w, binary.LittleEndian, &mixed{})
	binary.Write(w, binary.LittleEndian, []point{})
	binary.Write(w, binary.LittleEndian, map[int]int{})
	binary.Write(w, binary.LittleEndian, [2]bool{})
	binary.Write(w, binary.LittleEndian, "s")
	binary.Write(three())
	binary.Write(new(bytes.Buffer), binary.BigEndian, []*int32{})
	var any interface{} = 1
	binary.Write(w, binary.LittleEndian, any)
}

const myFmt = 'y'
