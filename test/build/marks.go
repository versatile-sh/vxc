package build

import (
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

func marksOf(files []string, now time.Time) []cache.Mark {
	out := make([]cache.Mark, len(files))
	for i, f := range files {
		out[i] = cache.MarkOf(f, now)
	}
	return out
}

func movedSince(was []cache.Mark, same func() bool) bool {
	doubt := false
	for _, m := range was {
		moved, unsure := m.Moved()
		if moved {
			return true
		}
		doubt = doubt || unsure
	}
	return doubt && !same()
}
