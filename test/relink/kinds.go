//go:build unix

package relink

import (
	stdmaps "maps"
	"slices"
	"strconv"
)

func (r *relinker) kinds() []string {
	seen := map[string]bool{}
	add := func(what string, kind int) { seen[what+" "+strconv.Itoa(kind)] = true }
	for g, f := range r.fr {
		s := r.sy(g)
		if r.mark[g]&mReach == 0 {
			continue
		}
		switch {
		case !r.known(g) || f.old.attr&aReach == 0:
			add("new", int(s.kind))
		case f.old.size != s.size:
			add("resized", int(s.kind))
		default:
			add("rewritten", int(s.kind))
		}
		if !s.linkers() && r.ch[s.home()] == nil {
			add("from an unchanged package", int(s.kind))
		}
	}
	for _, g := range r.state.textp {
		if r.mark[g]&mReach == 0 {
			add("gone", int(r.syms[g].kind))
		}
	}
	for k := range r.list {
		for _, g := range r.base1(uint32(k)) {
			if r.mark[g]&mReach == 0 {
				add("gone", int(r.syms[g].kind))
			}
		}
	}
	seen["several copies"] = len(r.hard) > 0
	seen["several packages"] = len(r.ch) > 1
	seen["init tasks"] = r.info[12] != 0 && r.mark[uint32(r.info[12])]&mFresh != 0
	stdmaps.DeleteFunc(seen, func(_ string, on bool) bool { return !on })
	return slices.Sorted(stdmaps.Keys(seen))
}
