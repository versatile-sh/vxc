package m

import (
	"slices"
	s2 "slices"
)

type item struct{ name string }

type list struct{ items []item }

func dropAll(xs []int, bad int) []int {
	for i := 0; i < len(xs); i++ {
		if xs[i] == bad {
			xs = append(xs[:i], xs[i+1:]...) // want `removing one element per loop iteration copies the rest of the slice`
			i--
		}
	}
	return xs
}

func (l *list) drop(name string) {
	for i, it := range l.items {
		if it.name == name {
			l.items = slices.Delete(l.items, i, i+1) // want `quadratic`
		}
	}
}

func drain(queue []int, run func(int)) {
	for len(queue) > 0 {
		k := len(queue) / 2
		run(queue[k])
		queue = s2.Delete(queue, k, k+1) // want `slices.DeleteFunc`
	}
}

func removeRef(refs []*item, x *item) []*item {
	for i, r := range refs {
		if r == x {
			return append(refs[:i], refs[i+1:]...)
		}
	}
	return refs
}

func unlink(refs *[]*item, dead []*item) {
	for _, d := range dead {
		*refs = removeRef(*refs, d) // want `removing one element`
	}
}

func inSwitch(xs []int) []int {
	for i := len(xs) - 1; i >= 0; i-- {
		switch xs[i] {
		case 0:
			xs = append(xs[:i], xs[i+1:]...) // want `removing one element`
			break
		}
	}
	return xs
}
