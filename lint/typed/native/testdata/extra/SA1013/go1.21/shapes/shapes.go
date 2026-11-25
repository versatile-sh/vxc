package shapes

import (
	"io"
	myio "io"
	"os"

	"example.com/fakeio"
)

type Offset = int64

type Own struct{}

func (Own) Seek(offset Offset, whence int) (int64, error) { return 0, nil }

type Other struct{}

func (Other) Seek(offset int64, whence int64) (int64, error) { return 0, nil }

type Ptr struct{}

func (*Ptr) Seek(offset int64, whence int) (int64, error) { return 0, nil }

type RS interface {
	io.Reader
	io.Seeker
}

type Holder struct{ S io.Seeker }

func seeks(s io.Seeker, f *os.File, rs RS, h Holder, fs fakeio.Seeker) {
	s.Seek(io.SeekStart, 0)
	s.Seek(io.SeekCurrent, 0)
	s.Seek(io.SeekEnd, 10)
	s.Seek(myio.SeekEnd, 10)
	s.Seek((io.SeekStart), (0))
	(s.Seek)(io.SeekStart, 0)
	(s).Seek(io.SeekStart, 0)
	s.Seek(io.SeekStart,
		0)
	s.Seek(
		io.SeekStart,
		len("abc"),
	)
	s.Seek(0, io.SeekStart)
	s.Seek(io.SeekStart, io.SeekStart)
	io.Seeker.Seek(s, io.SeekStart, 0)
	f.Seek(io.SeekStart, 0)
	rs.Seek(io.SeekEnd, 0)
	h.S.Seek(io.SeekCurrent, 0)
	Own{}.Seek(io.SeekStart, 0)
	Other{}.Seek(io.SeekStart, 0)
	(&Ptr{}).Seek(io.SeekStart, 0)
	fs.Seek(fakeio.SeekStart, 0)
	fs.Seek(io.SeekStart, 0)
	s.Seek(fakeio.SeekStart, 0)
	s.Seek(int64(os.SEEK_SET), 0)
	seek := s.Seek
	seek(io.SeekStart, 0)
	_, _ = s.Seek(io.SeekStart, 0)
	const SeekStart = io.SeekStart
	s.Seek(SeekStart, 0)
}

func generic[S io.Seeker](s S) {
	s.Seek(io.SeekStart, 0)
}
