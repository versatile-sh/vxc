package ir

import (
	"sync/atomic"
)

type task struct {
	done       chan unit
	edges      map[*task]unit
	transitive atomic.Bool
}

func (x *task) isTransitivelyDone() bool { return x == nil || x.transitive.Load() }

func (x *task) addEdge(y *task) {
	if x == y || y.isTransitivelyDone() {
		return
	}

	select {
	case <-x.done:
		panic("cannot add an edge to a done task")
	default:
	}

	if x.edges == nil {
		x.edges = make(map[*task]unit)
	}
	x.edges[y] = unit{}
}

func (x *task) markDone() {
	if x != nil {
		close(x.done)
	}
}

func (x *task) wait() {
	if x.isTransitivelyDone() {
		return
	}

	work := []*task{x}
	enqueued := map[*task]unit{x: {}}
	for i := 0; i < len(work); i++ {
		u := work[i]
		if u.isTransitivelyDone() {
			work[i] = nil
			continue
		}
		<-u.done

		for v := range u.edges {
			if _, ok := enqueued[v]; !ok {
				enqueued[v] = unit{}
				work = append(work, v)
			}
		}
	}

	for _, u := range work {
		if u != nil {
			u.transitive.Store(true)
		}
	}
}
