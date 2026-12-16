package linktool

import (
	"path/filepath"
	"slices"
	"sync"
)

// Source hands out the linkers that were built and remembers which ones a run asked for in vain.
type Source struct {
	// Dir holds the linkers. Fixed, when set, is used for every toolchain instead.
	Dir, Fixed string

	mu     sync.Mutex
	known  map[Toolchain]string
	wanted []Want
	notes  []string
}

// Want is a linker to build after the run.
type Want struct {
	Path string
	Toolchain
}

// Linker returns the state-saving linker for t, or "" as long as there is none: the stock linker does the work then.
func (s *Source) Linker(t Toolchain) string {
	if s == nil {
		return ""
	}
	if s.Fixed != "" {
		return s.Fixed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.known[t]; ok {
		return p
	}
	if s.known == nil {
		s.known = map[Toolchain]string{}
	}
	s.known[t] = ""
	if s.Dir == "" || !filepath.IsAbs(t.GOROOT) || !filepath.IsAbs(t.Tools) {
		return ""
	}
	path, err := Path(s.Dir, t)
	if err != nil {
		return ""
	}
	ready, wanted := Ready(path)
	if ready {
		s.known[t] = path
	} else if wanted {
		s.wanted = append(s.wanted, Want{path, t})
	} else if Once(path, "note") {
		s.notes = append(s.notes, "edits are linked by go's own linker, which takes longer: "+Failure(path))
	}
	return s.known[t]
}

// Notes returns what the user should hear once: why there will be no linker for a toolchain of this run.
func (s *Source) Notes() []string {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.notes)
}

// Wanted returns the linkers that the run could have used.
func (s *Source) Wanted() []Want {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.wanted)
}
