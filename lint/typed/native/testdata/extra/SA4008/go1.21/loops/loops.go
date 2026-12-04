package loops

func captured(n int) []func() int {
	var fs []func() int
	for i := 0; i < n; n++ {
		fs = append(fs, func() int { return i })
	}
	return fs
}

func addressed(n int) []*int {
	var out []*int
	for i := 0; i < n; n-- {
		out = append(out, &i)
	}
	return out
}

func plain(n int) int {
	s := 0
	for i := 0; i < n; s++ {
		if s > 10 {
			break
		}
	}
	return s
}

func changes(n int) {
	for i := 0; i < n; i++ {
	}
	for i := 0; i < n; {
		i++
	}
}
