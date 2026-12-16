package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	sizeFile  = "bytes"
	shareLock = "bytes.lock"
	recount   = 4096
)

type linkShare struct {
	dir   string
	limit int64
}

type shareRecord struct {
	counted, unused, announced int64
	lines                      int
	at                         time.Time
}

func (s linkShare) read() shareRecord {
	name := filepath.Join(s.dir, sizeFile)
	raw, err := readFile(name)
	if err != nil {
		return shareRecord{}
	}
	var r shareRecord
	if fi, err := os.Stat(name); err == nil {
		r.at = fi.ModTime()
	}
	head, rest, _ := strings.Cut(string(raw), "\n")
	if _, err := fmt.Sscan(head, &r.counted, &r.unused); err != nil || r.counted < 0 || r.unused < 0 || r.unused > r.counted {
		r.counted, r.unused = s.limit, 0
		r.lines = recount
	}
	for line := range strings.Lines(rest) {
		n, err := strconv.ParseInt(strings.TrimSpace(line), 10, 64)
		if err != nil {
			n = s.limit
		}
		r.announced += n
		r.lines++
	}
	return r
}

func (s linkShare) begin() {
	name := filepath.Join(s.dir, sizeFile)
	if exists(name) {
		return
	}
	unlock, ok := waitLock(filepath.Join(s.dir, shareLock))
	if !ok {
		return
	}
	defer unlock()
	entries, err := os.ReadDir(s.dir)
	if exists(name) {
		return
	}
	first := "0 0\n"
	if err != nil || slices.ContainsFunc(entries, os.DirEntry.IsDir) {
		first = fmt.Sprintf("%d %d\n", s.limit, s.limit)
	}
	_ = writeFile(name, []byte(first))
}

func (s linkShare) take(n int64) bool {
	unlock, ok := waitLock(filepath.Join(s.dir, shareLock))
	if !ok {
		return false
	}
	defer unlock()
	if r := s.read(); r.counted+r.announced+n > s.limit {
		return false
	}
	return s.add(n)
}

func (s linkShare) correct(n int64) {
	if unlock, ok := waitLock(filepath.Join(s.dir, shareLock)); ok {
		defer unlock()
		s.add(n)
	}
}

func (s linkShare) add(n int64) bool {
	f, err := openFile(filepath.Join(s.dir, sizeFile), os.O_RDWR|os.O_CREATE|os.O_APPEND)
	if err != nil {
		return false
	}
	defer f.Close()
	line := strconv.FormatInt(n, 10) + "\n"
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	var last [1]byte
	if fi.Size() == 0 {
		line = "0 0\n" + line
	} else if _, err := f.ReadAt(last[:], fi.Size()-1); err != nil || last[0] != '\n' {
		line = "\n" + line
	}
	_, err = f.WriteString(line)
	return err == nil
}

func (s linkShare) counted(total, unused int64, lines int) {
	unlock, ok := waitLock(filepath.Join(s.dir, shareLock))
	if !ok {
		return
	}
	defer unlock()
	var out bytes.Buffer
	fmt.Fprintf(&out, "%d %d\n", total, unused)
	if raw, err := readFile(filepath.Join(s.dir, sizeFile)); err == nil {
		i := 0
		for line := range strings.Lines(string(raw)) {
			if i > lines {
				out.WriteString(line)
			}
			i++
		}
	}
	tmp := filepath.Join(s.dir, sizeFile+".new")
	if writeFile(tmp, out.Bytes()) == nil {
		_ = os.Rename(tmp, filepath.Join(s.dir, sizeFile))
	}
}

func (r shareRecord) helps(now time.Time) bool {
	return r.lines >= recount || r.announced != 0 || r.unused > 0 || now.Sub(r.at) > savedIdle
}

// SavedLinkBytes returns what everything in a folder of saved links takes or is announced to take. The folder keeps its own record and
// bound, so whoever adds up the caches counts this number and nothing else of it.
func SavedLinkBytes(root string) int64 {
	r := linkShare{root, savedBytes}.read()
	return r.counted + r.announced
}
