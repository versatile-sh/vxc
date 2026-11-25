package shapes

type T struct{ m map[string]int }

func guards(m map[string]int, k string, t T, mm map[int]map[int]int) {
	if _, ok := m[k]; ok {
		delete(m, k)
	}
	if _, ok := (m)[(k)]; ok {
		delete((m), (k))
	}
	if _, ok := m[k]; ok {
		(delete)(m, k)
	}
	if _, ok := m[k]; ok {
		{
			delete(m, k)
		}
	}
	if _, ok := m[k]; ok {
		delete(m, k)
	} else {
	}
	if _, ok := m[k]; ok {
		delete(m, k)
	} else {
		println()
	}
	if _, found := m[k]; found {
		delete(m, k)
	}
	if _, ok := m[k]; ok == true {
		delete(m, k)
	}
	if _, ok := t.m[k]; ok {
		delete(t.m, k)
	}
	if _, ok := t.m[k]; ok {
		delete(m, k)
	}
	if _, ok := m[k+"x"]; ok {
		delete(m, k+"x")
	}
	if _, ok := m[k+"x"]; ok {
		delete(m, "x"+k)
	}
	if _, ok := mm[0][1]; ok {
		delete(mm[0], 1)
	}
	if _, ok := m[k]; ok {
		delete(m,
			k)
	}
	var ok bool
	if _, ok = m[k]; ok {
		delete(m, k)
	}
	if _, ok := m[k]; ok {
		delete(m, k)
		delete(m, k)
	}
	if _, ok := m[k]; !ok {
		delete(m, k)
	}
}

func generic[K comparable, V any](m map[K]V, k K) {
	if _, ok := m[k]; ok {
		delete(m, k)
	}
}

func shadowed(m map[string]int, k string) {
	delete := func(map[string]int, string) {}
	if _, ok := m[k]; ok {
		delete(m, k)
	}
}
