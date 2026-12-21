package typed

import (
	"bytes"
	"crypto/sha256"
	"slices"
	"sync"

	"github.com/versatile-sh/vxc/kit/cache"
)

const declaredBits = 1 << 21

type declaredNames []byte

func nameBit(s string) uint32 {
	h := uint32(2166136261)
	for i := range len(s) {
		h = (h ^ uint32(s[i])) * 16777619
	}
	return (h ^ h>>21) % declaredBits
}

func (d declaredNames) add(s string) { i := nameBit(s); d[i/8] |= 1 << (i % 8) }

func (d declaredNames) has(s string) bool { i := nameBit(s); return d[i/8]&(1<<(i%8)) != 0 }

func declaredBy(scans []demandScan) declaredNames {
	d := make(declaredNames, declaredBits/8)
	for i := range scans {
		for _, u := range scans[i].units {
			for _, name := range u.names {
				d.add(name)
			}
			if u.recv != "" {
				d.add(u.recv)
			}
		}
	}
	return d
}

type seedPlan struct {
	store    cache.Store
	declared cache.Key
	names    declaredNames
}

func (g *graph) seedPlan() (*seedPlan, bool) {
	if g.opts.Store == nil {
		return nil, false
	}
	var b bytes.Buffer
	write(&b, schema, "demandseeds")
	for _, n := range g.nodes {
		if !n.declared() {
			write(&b, "r")
			continue
		}
		k, keyed := n.scanKey()
		if !keyed {
			return nil, false
		}
		flag := "-"
		if n.strippable() {
			flag = "s"
		}
		write(&b, flag, string(k[:]))
	}
	p := &seedPlan{store: g.opts.Store, declared: sha256.Sum256(b.Bytes())}
	if raw, ok, err := p.store.Get(part(p.declared, "names")); err == nil && ok && len(raw) == sha256.Size+declaredBits/8 {
		if bits := raw[sha256.Size:]; p.sum(bits) == cache.Key(raw[:sha256.Size]) {
			p.names = bits
		}
	}
	return p, true
}

func (p *seedPlan) sum(bits []byte) cache.Key {
	return sha256.Sum256(slices.Concat(p.declared[:], bits))
}

func (p *seedPlan) key(nodes []*node, scans []demandScan) (cache.Key, bool) {
	var seeds []string
	for i, n := range nodes {
		if n.declared() {
			continue
		}
		if len(scans[i].units) > 0 {
			return cache.Key{}, false
		}
		for _, s := range scans[i].seeds {
			if p.names.has(s) {
				seeds = append(seeds, s)
			}
		}
	}
	slices.Sort(seeds)
	var b bytes.Buffer
	b.Write(p.declared[:])
	write(&b, slices.Compact(seeds)...)
	return sha256.Sum256(b.Bytes()), true
}

func (p *seedPlan) load(nodes []*node, scans []demandScan) (*wantSet, []cache.Key, bool) {
	k, ok := p.key(nodes, scans)
	if !ok {
		return nil, nil, false
	}
	raw, ok, err := p.store.Get(k)
	if err != nil || !ok {
		return nil, nil, false
	}
	return decodePlan(raw, nodes)
}

func (p *seedPlan) save(nodes []*node, scans []demandScan, plan []byte) {
	if p.names == nil {
		p.names = declaredBy(scans)
		sum := p.sum(p.names)
		if p.store.Put(part(p.declared, "names"), slices.Concat(sum[:], p.names)) != nil {
			return
		}
	}
	if k, ok := p.key(nodes, scans); ok {
		_ = p.store.Put(k, plan)
	}
}

func (g *graph) scanDemand(workers int, scans []demandScan, wanted func(*node) bool) bool {
	ok := make([]bool, len(g.nodes))
	next := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range next {
				scans[i], ok[i] = g.nodes[i].scan()
			}
		})
	}
	for i, n := range g.nodes {
		if wanted(n) {
			next <- i
		} else {
			ok[i] = true
		}
	}
	close(next)
	wg.Wait()
	return !slices.Contains(ok, false)
}
