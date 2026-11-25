package shapes

type Bytes []byte

type Alias = []int

func loops(bs []int, other []int, arr [8]int, named Bytes, al Alias, n, off int) {
	for i := 0; i < n; i++ {
		bs[i] = bs[off+i]
	}
	var i int
	for i = 0; i < n; i++ {
		bs[i] = bs[off+i]
	}
	for (i) = 0; i < n; i++ {
		bs[i] = bs[off+i]
	}
	for j := 0x0; j < n; j++ {
		bs[j] = bs[off+j]
	}
	for j := -0; j < n; j++ {
		bs[j] = bs[off+j]
	}
	for j := (0); j < n; j++ {
		bs[j] = bs[off+j]
	}
	for j := 1; j < n; j++ {
		bs[j] = bs[off+j]
	}
	for j := 0; (j) < (n); (j)++ {
		(bs)[(j)] = (bs)[(off + j)]
	}
	for j := 0; j < n; j++ {
		bs[j] = bs[(off)+(j)]
	}
	for j := 0; j < n; j++ {
		{
			bs[j] = bs[off+j]
		}
	}
	for j := 0; j < n; j++ {
		{
			{
				bs[j] = bs[off+j]
			}
		}
	}
	for j := 0; j < n; j++ {
		bs[j] = bs[j+off]
	}
	for j := 0; j < n; j++ {
		bs[j] = other[off+j]
	}
	for j := 0; j < n; j++ {
		other[j] = bs[off+j]
	}
	for j := 0; j <= n; j++ {
		bs[j] = bs[off+j]
	}
	for j := 0; j < n; j += 1 {
		bs[j] = bs[off+j]
	}
	for j := 0; j < n; j-- {
		bs[j] = bs[off+j]
	}
	for j := 0; j < len(bs); j++ {
		bs[j] = bs[off+j]
	}
	for j := 0; j < n; j++ {
		bs[j] = bs[off-j]
	}
	for j := 0; j < n; j++ {
		bs[j] += bs[off+j]
	}
	for j := 0; j < n; j++ {
		bs[j] = bs[off+j]
		_ = j
	}
	for j, k := 0, 0; j < n; j++ {
		bs[j] = bs[off+k]
	}
	for j := 0; j < n; j++ {
		arr[j] = arr[off+j]
	}
	for j := 0; j < n; j++ {
		named[j] = named[off+j]
	}
	for j := 0; j < n; j++ {
		al[j] = al[off+j]
	}
	for k := 0; k < n; k++ {
		bs[i] = bs[off+i]
	}
	for j := 0; j < n; j++ {
		bs[j] = bs[n+j]
	}
	for j := 0; j < n; j++ {
		bs[j] = bs[j+j]
	}
}

func generic[S ~[]E, E any](s S, n, off int) {
	for i := 0; i < n; i++ {
		s[i] = s[off+i]
	}
}

func mixed[S []int | [4]int](s S, n, off int) {
	for i := 0; i < n; i++ {
		s[i] = s[off+i]
	}
}

func pointer(p *[4]int, n, off int) {
	for i := 0; i < n; i++ {
		p[i] = p[off+i]
	}
}

func shadowed(bs []int, n, off int) {
	{
		len := 0
		for i := len; i < n; i++ {
			bs[i] = bs[off+i]
		}
	}
	type int = string
	var s []int
	for i := 0; i < n; i++ {
		s[i] = s[off+i]
	}
	m := map[int]int{}
	for i := 0; i < n; i++ {
		m[""] = m[""]
	}
}

func maps(m map[int]int, n, off int) {
	for i := 0; i < n; i++ {
		m[i] = m[off+i]
	}
}
