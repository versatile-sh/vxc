package shapes

type K struct{ m map[string][]int }

func key() string { return "" }

func guards(m map[string][]int, n map[string]int, f map[string]float64, k K, s string, mm map[string]map[string]int) {
	if _, ok := m[s]; ok {
		m[s] = append(m[s], 1)
	} else {
		m[s] = []int{1}
	}
	if _, ok := m[s]; ok {
		m[s] = append(m[s], 1, 2)
	} else {
		m[s] = []int{1, 2}
	}
	if _, ok := m[s]; ok {
		m[s] = append(m[s])
	} else {
		m[s] = []int{}
	}
	if _, ok := m[s]; ok {
		m[s] = append(m[s], 1)
	} else {
		m[s] = []int{2}
	}
	if _, ok := m[s]; ok {
		m[s] = append((m[s]), (1))
	} else {
		m[s] = ([]int{1})
	}
	if _, ok := (m[s]); ok {
		(m[s]) = append(m[s], 1)
	} else {
		m[s] = []int{1}
	}
	if _, ok := n[s]; ok {
		n[s] += 2
	} else {
		n[s] = 2
	}
	if _, ok := n[s]; ok {
		n[s] += 2
	} else {
		n[s] = 3
	}
	if _, ok := n[s]; ok {
		n[s]++
	} else {
		n[s] = 1
	}
	if _, ok := n[s]; ok {
		n[s]++
	} else {
		n[s] = 0x1
	}
	if _, ok := n[s]; ok {
		n[s]++
	} else {
		n[s] = +1
	}
	if _, ok := f[s]; ok {
		f[s]++
	} else {
		f[s] = 1.0
	}
	if _, ok := n[s]; ok {
		n[s]--
	} else {
		n[s] = 1
	}
	if _, ok := n[key()]; ok {
		n[key()]++
	} else {
		n[key()] = 1
	}
	if _, ok := k.m[s]; ok {
		k.m[s] = append(k.m[s], 1)
	} else {
		k.m[s] = []int{1}
	}
	if _, ok := mm[s]["x"]; ok {
		mm[s]["x"]++
	} else {
		mm[s]["x"] = 1
	}
	if _, ok := n[s]; ok {
	label:
		n[s]++
		goto label
	} else {
		n[s] = 1
	}
	if _, ok := n[s]; ok {
		{
			n[s]++
		}
	} else {
		{
			n[s] = 1
		}
	}
	var ok bool
	if _, ok = n[s]; ok {
		n[s]++
	} else {
		n[s] = 1
	}
	if v, ok := n[s]; ok {
		n[s] = v + 1
	} else {
		n[s] = 1
	}
	if _, ok := n[s]; !ok {
		n[s]++
	} else {
		n[s] = 1
	}
	if _, ok := n[s]; ok {
		n[s]++
	} else if true {
		n[s] = 1
	}
	if _, ok := n[s]; ok {
		n[s]++
	}
}

func generic[M ~map[string]int](g M, s string) {
	if _, ok := g[s]; ok {
		g[s]++
	} else {
		g[s] = 1
	}
}
