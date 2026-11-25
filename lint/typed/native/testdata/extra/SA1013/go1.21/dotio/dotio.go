package dotio

import . "io"

func dotted(s Seeker) {
	s.Seek(SeekStart, 0)
	s.Seek(0, SeekStart)
}
