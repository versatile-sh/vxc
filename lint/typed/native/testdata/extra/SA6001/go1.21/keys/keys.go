package keys

type B []byte
type MB []myByte
type myByte byte

func lookups(m map[string]int, k []byte, b B, mb MB, i int) {
	s := string(k)
	_ = m[s]
	t := string(b)
	_ = m[t]
	u := string(mb)
	_ = m[u]
	v := string(k)
	_ = m[v]
	_ = m[v]
	w := string(k)
	_ = m[w]
	_ = w
	x := string(k)
	_ = m[x+"a"]
	_ = m[string(k)]
	y := string(k)
	m[y] = 1
	z := string(k)
	_, ok := m[z]
	_ = ok
	idx := []string{"a"}
	q := string(k)
	_ = m[idx[0]+q]
	r := string(k)
	n := map[string]int{}
	_ = m[r] + n[r]
}

func gen[S ~[]byte | ~string, M ~map[string]int](m M, s S, k []byte) {
	t := string(k)
	_ = m[t]
}

func loopvar(m map[string]int, ks [][]byte) {
	for _, k := range ks {
		s := string(k)
		_ = m[s]
	}
}
