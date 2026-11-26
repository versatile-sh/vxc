package nilness

import (
	"container/heap"
	"slices"

	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

type dense struct{ l lattice }

func (dense) ident() []ValueNilness { return nil }

func (s dense) equals(a, b []ValueNilness) bool {
	nmin := min(len(a), len(b))
	ident := s.l.Ident()
	return slices.EqualFunc(a[:nmin], b[:nmin], s.l.Equals) &&
		!slices.ContainsFunc(a[nmin:], func(e ValueNilness) bool { return !s.l.Equals(e, ident) }) &&
		!slices.ContainsFunc(b[nmin:], func(e ValueNilness) bool { return !s.l.Equals(e, ident) })
}

func (s dense) merge(a, b []ValueNilness) []ValueNilness {
	if len(a) == 0 {
		return b
	} else if len(b) == 0 {
		return a
	}
	out := make([]ValueNilness, max(len(a), len(b)))
	for k := range max(len(a), len(b)) {
		av := s.l.Ident()
		bv := s.l.Ident()
		if k < len(a) {
			av = a[k]
		}
		if k < len(b) {
			bv = b[k]
		}
		out[k] = s.l.Merge(av, bv)
	}
	return out
}

type analysisResult struct {
	ins [][]ValueNilness
}

func (a *analysisResult) In(nid int) []ValueNilness { return a.ins[nid] }

type blockInfo struct {
	dirty bool
	preds []blockEdge
	in    []ValueNilness
	out   [][]ValueNilness
}

type blockEdge struct {
	node int
	i    int
}

type fwdBuilder struct {
	l        dense
	cfg      *ir.Function
	transfer func(from, to int, fact []ValueNilness) []ValueNilness
	blocks   []blockInfo
	queue    nodeHeap
}

func forward(g *ir.Function, entry map[int][]ValueNilness, transfer func(from, to int, fact []ValueNilness) []ValueNilness) *analysisResult {
	nNodes := g.NumNodes()
	fb := &fwdBuilder{cfg: g, transfer: transfer, blocks: make([]blockInfo, nNodes)}
	fb.queue.init(g)
	for ni := range nNodes {
		b := &fb.blocks[ni]
		outs := 0
		for succID := range g.Out(ni) {
			succ := &fb.blocks[succID]
			succ.preds = append(succ.preds, blockEdge{ni, outs})
			outs++
		}
		fact, ok := entry[ni]
		if !ok {
			fact = fb.l.ident()
		}
		b.in = fact
		b.out = slices.Repeat([][]ValueNilness{fb.l.ident()}, outs)
		b.dirty = true
		fb.queue.enqueue(ni)
	}
	fb.propagate()
	a := analysisResult{ins: make([][]ValueNilness, nNodes)}
	for pred := range nNodes {
		a.ins[pred] = fb.blocks[pred].in
	}
	return &a
}

type nodeHeap struct {
	heap        []int
	deferred    []int
	inQueue     []int64
	prio        []int
	currentPrio int
}

func postorder(g *ir.Function) []int {
	numNodes := g.NumNodes()
	if numNodes == 0 {
		return nil
	}
	result := make([]int, 0, numNodes)
	visited := newBitset(numNodes)
	onStack := newBitset(numNodes)
	var visit func(u int)
	visit = func(u int) {
		if !visited.add(u) {
			return
		}
		onStack.add(u)
		for v := range g.Out(u) {
			if onStack.contains(v) {
				continue
			}
			visit(v)
		}
		onStack.remove(u)
		result = append(result, u)
	}
	for u := range numNodes {
		visit(u)
	}
	return result
}

type bitset []uint64

func newBitset(n int) bitset { return make(bitset, (n+63)/64) }

func (b bitset) add(u int) bool {
	if b.contains(u) {
		return false
	}
	b[u/64] |= 1 << (u % 64)
	return true
}

func (b bitset) remove(u int) { b[u/64] &= ^(1 << (u % 64)) }

func (b bitset) contains(u int) bool { return b[u/64]&(1<<(u%64)) != 0 }

func (h *nodeHeap) init(g *ir.Function) {
	nNodes := g.NumNodes()
	*h = nodeHeap{
		inQueue:     make([]int64, (nNodes+63)/64),
		prio:        make([]int, nNodes),
		currentPrio: -1,
	}
	order := postorder(g)
	slices.Reverse(order)
	for p, nid := range order {
		h.prio[nid] = p
	}
}

func (h *nodeHeap) enqueue(nid int) {
	if h.inQueue[nid/64]&(1<<(nid%64)) != 0 {
		return
	}
	h.inQueue[nid/64] |= 1 << (nid % 64)
	if h.currentPrio >= 0 && h.prio[nid] <= h.currentPrio {
		h.deferred = append(h.deferred, nid)
	} else {
		heap.Push(h, nid)
	}
}

func (h *nodeHeap) dequeue() int {
	if len(h.heap) == 0 {
		h.heap, h.deferred = h.deferred, h.heap[:0]
		h.currentPrio = -1
		heap.Init(h)
	}
	nid := h.heap[0]
	heap.Pop(h)
	h.inQueue[nid/64] &^= 1 << (nid % 64)
	h.currentPrio = h.prio[nid]
	return nid
}

func (h *nodeHeap) pending() bool     { return len(h.heap) != 0 || len(h.deferred) != 0 }
func (h nodeHeap) Len() int           { return len(h.heap) }
func (h nodeHeap) Less(i, j int) bool { return h.prio[h.heap[i]] < h.prio[h.heap[j]] }
func (h nodeHeap) Swap(i, j int)      { h.heap[i], h.heap[j] = h.heap[j], h.heap[i] }
func (h *nodeHeap) Push(x any)        { h.heap = append(h.heap, x.(int)) }
func (h *nodeHeap) Pop() any {
	n := len(h.heap)
	x := h.heap[n-1]
	h.heap = h.heap[:n-1]
	return x
}

func (fb *fwdBuilder) merge(a, b []ValueNilness) []ValueNilness {
	if fb.l.equals(a, b) {
		return a
	}
	return fb.l.merge(a, b)
}

func (fb *fwdBuilder) propagate() {
	for fb.queue.pending() {
		bi := fb.queue.dequeue()
		block := &fb.blocks[bi]
		var in []ValueNilness
		first := true
		for _, edge := range block.preds {
			pred := &fb.blocks[edge.node]
			var edgeFact []ValueNilness
			if pred.dirty {
				edgeFact = fb.l.ident()
			} else {
				edgeFact = pred.out[edge.i]
			}
			if first {
				in = edgeFact
				first = false
			} else {
				in = fb.merge(in, edgeFact)
			}
		}
		if first {
			in = block.in
		}
		if !block.dirty && fb.l.equals(in, block.in) {
			continue
		}
		block.in = in
		i := 0
		for succNum := range fb.cfg.Out(bi) {
			edgeFact := fb.transfer(bi, succNum, in)
			if block.dirty || !fb.l.equals(block.out[i], edgeFact) {
				block.out[i] = edgeFact
				fb.queue.enqueue(succNum)
			}
			i++
		}
		block.dirty = false
	}
}
