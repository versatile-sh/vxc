package extras

import "time"

type reader struct{}

func (reader) Now() int { return 0 }

func Shadows(time reader) int { return time.Now() }

func Reads() any { return time.Now() } // want `time\.Now: read time`
