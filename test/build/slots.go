package build

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"sync"
)

const (
	forLink = iota
	forVet
	slotKinds

	slotsPerLeast = 8
	orderOfFacts  = -1
)

// Slots are the processes a run starts at once to build and vet. A compile of a dependency never waits; links and vets take what
// compiles leave, but always a few, in the order of Rank. Nil Slots hold nothing back.
type Slots struct {
	mu        sync.Mutex
	all       int
	compiling int
	busy      [slotKinds]int
	waiting   []slotTurn
	rank      map[string]int
}

type slotTurn struct {
	kind, order int
	pass        chan struct{}
}

// NewSlots returns n slots.
func NewSlots(n int) *Slots { return &Slots{all: max(1, n)} }

// Rank sets the order of the tested packages: the first one is linked and vetted first, one that is not named comes last.
func (s *Slots) Rank(importPaths []string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rank = make(map[string]int, len(importPaths))
	for i, p := range importPaths {
		s.rank[p] = i
	}
}

// Link waits until the test binary of importPath may be built and returns what gives the slot back.
func (s *Slots) Link(importPath string) (leave func()) {
	return s.enter(forLink, func() int { return s.placeOf(importPath) })
}

func (s *Slots) vet(path string, facts bool) (leave func()) {
	return s.enter(forVet, func() int {
		if facts {
			return orderOfFacts
		}
		if _, tested, variant := strings.Cut(path, " ["); variant {
			path = strings.TrimSuffix(tested, ".test]")
		}
		return s.placeOf(path)
	})
}

func (s *Slots) placeOf(importPath string) int {
	if i, ok := s.rank[importPath]; ok {
		return i
	}
	return math.MaxInt
}

func (s *Slots) compile() (leave func()) {
	if s == nil {
		return func() {}
	}
	s.mu.Lock()
	s.compiling++
	s.mu.Unlock()
	return s.leaving(&s.compiling)
}

func (s *Slots) enter(kind int, order func() int) (leave func()) {
	if s == nil {
		return func() {}
	}
	s.mu.Lock()
	turn := slotTurn{kind, order(), make(chan struct{})}
	at, _ := slices.BinarySearchFunc(s.waiting, turn, func(w, t slotTurn) int { return cmp.Or(cmp.Compare(w.order, t.order), -1) })
	s.waiting = slices.Insert(s.waiting, at, turn)
	s.admit()
	s.mu.Unlock()
	<-turn.pass
	return s.leaving(&s.busy[kind])
}

func (s *Slots) leaving(count *int) func() {
	return sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		*count--
		s.admit()
	})
}

func (s *Slots) admit() {
	least := (s.all + slotsPerLeast - 1) / slotsPerLeast
	for {
		room := s.compiling+s.busy[forLink]+s.busy[forVet] < s.all
		at := slices.IndexFunc(s.waiting, func(t slotTurn) bool { return room || s.busy[t.kind] < least })
		if at < 0 {
			return
		}
		s.busy[s.waiting[at].kind]++
		close(s.waiting[at].pass)
		s.waiting = slices.Delete(s.waiting, at, at+1)
	}
}
