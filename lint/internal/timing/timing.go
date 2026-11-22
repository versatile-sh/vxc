// Package timing counts the calls and the time of the named parts of a run, rules and phases, one Table per goroutine,
// merged at the end; a tier adds its own kinds and names.
package timing

import (
	"cmp"
	"slices"
	"time"
)

// Stat is the work of one part of a run: Kind is what it is (rule, phase), Name which one.
type Stat struct {
	Kind  string
	Name  string
	Calls int64
	Time  time.Duration
}

// Add counts one call that took d.
func (s *Stat) Add(d time.Duration) {
	s.Calls++
	s.Time += d
}

type key struct{ kind, name string }

// Table holds the stats of one goroutine; it is not safe for concurrent use.
type Table struct{ stats map[key]*Stat }

// Get returns the stat of kind and name, created on first use.
func (t *Table) Get(kind, name string) *Stat {
	k := key{kind, name}
	s := t.stats[k]
	if s == nil {
		if t.stats == nil {
			t.stats = map[key]*Stat{}
		}
		s = &Stat{Kind: kind, Name: name}
		t.stats[k] = s
	}
	return s
}

// Merge sums the tables by kind and name, the slowest first.
func Merge(tables ...*Table) []Stat {
	var sum Table
	for _, t := range tables {
		for _, s := range t.stats {
			m := sum.Get(s.Kind, s.Name)
			m.Calls += s.Calls
			m.Time += s.Time
		}
	}
	out := make([]Stat, 0, len(sum.stats))
	for _, s := range sum.stats {
		out = append(out, *s)
	}
	slices.SortFunc(out, func(a, b Stat) int {
		return cmp.Or(cmp.Compare(b.Time, a.Time), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name))
	})
	return out
}
