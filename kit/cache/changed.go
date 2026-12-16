package cache

import (
	"time"
)

const (
	clockSlack = 20 * time.Millisecond
	coarseStep = 2 * time.Second
)

// ChangedSince reports whether the file or directory at path was written, replaced or renamed into place at since or
// later, by the clock of its file system; it is false for a path that is gone.
func ChangedSince(path string, since time.Time) bool {
	st, _, err := statOf(path)
	return err == nil && stampedSince(st.mtime, st.ctime, since)
}

func stampedSince(mtime, ctime int64, since time.Time) bool {
	slack := clockSlack
	if mtime%int64(time.Second) == 0 && ctime%int64(time.Second) == 0 {
		slack = coarseStep
	}
	return max(mtime, ctime) >= since.Add(-slack).UnixNano()
}

// Mark is what the file system said of a file at one moment, taken before the file is read.
type Mark struct {
	path string
	st   stat
	gone bool
	at   time.Time
}

// MarkOf marks the file at path at the moment now.
func MarkOf(path string, now time.Time) Mark {
	st, _, err := statOf(path)
	return Mark{path: path, st: st, gone: err != nil, at: now}
}

// Path is the file the mark was taken of.
func (m Mark) Path() string { return m.path }

// Moved compares the mark with the file now, as Since does.
func (m Mark) Moved() (moved, unsure bool) { return m.Since(MarkOf(m.path, time.Time{})) }

// Since compares the mark with a later one of the same file: moved when it was written, replaced or removed in between,
// unsure when it was so young at m that a coarse clock could hide a second write.
func (m Mark) Since(later Mark) (moved, unsure bool) {
	return later.st != m.st || later.gone != m.gone, !later.gone && stampedSince(later.st.mtime, later.st.ctime, m.at)
}
