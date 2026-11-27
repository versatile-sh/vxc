package ir

import (
	"math"
)

type sccState struct {
	fn    *Function
	index int
	lows  BlockMap[int]
	F     []int
	sccs  []*SCC
}

func (s *sccState) scc(v *BasicBlock) {
	vi := v.Index
	lows := s.lows

	s.index += 2
	lows[vi] = s.index

	for _, w := range v.Succs {
		wi := w.Index

		if lows[wi] == 0 {
			s.scc(w)
		}

		if lows[wi] < lows[vi] {
			lows[vi] = lows[wi] | 1
		}
	}

	if lows[vi]&1 == 0 {
		leaderLow := lows[vi]

		scc := &SCC{
			Index: len(s.sccs),
		}
		F := s.F
		for lows[F[len(F)-1]] >= leaderLow {
			x := F[len(F)-1]
			F = F[:len(F)-1]

			lows[x] = math.MaxInt
			scc.Blocks = append(scc.Blocks, s.fn.Blocks[x])
			s.fn.Blocks[x].SCC = scc
		}
		s.F = F

		lows[vi] = math.MaxInt
		scc.Blocks = append(scc.Blocks, v)
		v.SCC = scc
		s.sccs = append(s.sccs, scc)
	} else {
		s.F = append(s.F, vi)
	}
}

func buildSCCs(fn *Function) {
	n := len(fn.Blocks)

	if n == 0 {
		return
	}

	state := sccState{
		fn:    fn,
		index: 0,
		lows:  make(BlockMap[int], n+1),
		F:     []int{n},
	}

	state.scc(fn.Blocks[0])

	seen := make([]bool, len(state.sccs))
	for _, scc := range state.sccs {
		clear(seen)
		for _, b := range scc.Blocks {
			for _, succ := range b.Succs {
				if succ.SCC != b.SCC && !seen[succ.SCC.Index] {
					b.SCC.Succs = append(b.SCC.Succs, succ.SCC)
					succ.SCC.Preds = append(succ.SCC.Preds, b.SCC)
					seen[succ.SCC.Index] = true
				}
			}
		}
	}

	fn.SCCs = state.sccs

	for _, scc := range fn.SCCs {
		scc.reachable.SetBit(&scc.reachable, scc.Index, 1)
		for _, succ := range scc.Succs {
			scc.reachable.Or(&scc.reachable, &succ.reachable)
		}
	}
}
