package shapes

type ints interface{ ~[]int | [3]int }

func union[S ints](s S, n, off int) {
	for i := 0; i < n; i++ {
		s[i] = s[off+i]
	}
}

func unionNamed[S interface{ ~[]int }](s S, t S, n, off int) {
	for i := 0; i < n; i++ {
		s[i] = s[off+i]
	}
	for i := 0; i < n; i++ {
		s[i] = t[off+i]
	}
}

func arrays[A ~[3]int](a A, n, off int) {
	for i := 0; i < n; i++ {
		a[i] = a[off+i]
	}
}

func labelled(bs []int, n, off int) {
	for i := 0; i < n; i++ {
		bs[i] = bs[off+i]
	}
outer:
	for i := 0; i < n; i++ {
		bs[i] = bs[off+i]
		continue outer
	}
}
